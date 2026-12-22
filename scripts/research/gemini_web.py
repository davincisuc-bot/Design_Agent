# -*- coding: utf-8 -*-
"""Gemini 웹(로그인된 내장 브라우저)으로 리서치할 때 쓰는 도우미. API·크레딧을 쓰지 않는다.

python3 -X utf8 scripts/research/gemini_web.py js [시작 끝]   남은 대상을 묶음으로 보내는 JS 출력 (gemini.google.com 탭에서 실행)
python3 -X utf8 scripts/research/gemini_web.py save FILE...  결과 파일(브라우저 도구가 저장한 tool-results/*.txt)을 out/에 저장
"""
import json, os, re, sys

R = os.path.abspath(os.path.join(os.path.dirname(os.path.abspath(__file__)), "../..")) + "/"
S = json.load(open(R + "data/research/subjects.json"))
BY = {s["id"]: s for s in S}
ns = {}
exec(open(R + "scripts/study/book_mv.py").read(), ns)
MV = [b[1] for b in ns["BOOK"]]
src = open(R + "scripts/research/run.py").read()
exec(src[src.index("COMMON='''"):src.index("def job(")], ns)
NEED = ["name_ko", "name_en", "summary", "visual_traits", "colors", "mood_words", "movement_40"]


def out(i):
    return R + f"data/research/out/{i}.json"


def unbrace(t):
    return t.replace("{{", "{").replace("}}", "}")


def schema(t):
    t = t.replace(ns["COMMON"], "")
    return unbrace(t[t.index("JSON 스키마:") + 8:].strip())


def head():
    rules = unbrace(ns["COMMON"].replace("{mv}", ", ".join(MV))).replace("JSON 하나로만 답하세요.", "").strip()
    return ('디자인 영감 데이터베이스를 위해 아래 대상을 하나씩 구글 검색으로 조사하고, 결과를 JSON 배열(코드 블록 하나)로만 답하세요. '
            '각 항목에 "_id"와 실제로 참고한 웹페이지 주소 배열 "_web"(1~3개, 확인한 실제 URL만)을 꼭 넣으세요. 모든 대상을 다 답하세요.\n'
            f'[person 스키마]\n{schema(ns["PERSON"])}\n[topic 스키마]\n{schema(ns["TOPIC"])}\n[공통 규칙]\n{rules}\n[대상]\n')


JS = r"""window.ALL=%s;window.H=%s;window.R={};window.LOG=[];
window.zz=ms=>new Promise(r=>setTimeout(r,ms));
window.busy=()=>[...document.querySelectorAll('button')].some(b=>/중지/.test(b.getAttribute('aria-label')||''));
window.grab=async()=>{[...document.querySelectorAll('button')].filter(b=>b.textContent.trim()==='코드').forEach(b=>b.click());await zz(2500);for(const p of document.querySelectorAll('pre'))for(const m of p.textContent.matchAll(/"_id"\s*:\s*"(s\d+)"/g))R[m[1]]=p.textContent};
window.go=async(ls,first)=>{const e=document.querySelector('[contenteditable=true]');e.focus();document.execCommand('selectAll');document.execCommand('insertText',false,(first?H:'같은 규칙과 스키마로, 구글 검색을 해서 다음 대상을 모두 조사해 JSON 배열(코드 블록 하나)로만 답하세요. "_web"에는 실제 확인한 URL을 넣으세요.\n')+ls.join('\n'));await zz(1200);const b=[...document.querySelectorAll('button')].find(b=>/보내기|제출|전송/.test(b.getAttribute('aria-label')||''));if(b)b.click();await zz(3000);let i=0;while(busy()&&i++<600)await zz(1000);await zz(2000);await grab();LOG.push([ls[0].slice(6,10),i,Object.keys(R).length])};
(async()=>{try{for(let k=0;k<ALL.length;k+=6)await go(ALL.slice(k,k+6),k==0);LOG.push('end')}catch(e){LOG.push('ERR '+e)}})();
await zz(5000);JSON.stringify([ALL.length,busy()])
// 진행 확인: JSON.stringify([LOG,busy()])
// 꺼내기(길게 만들어 파일로 저장되게 함): JSON.stringify([...new Set(Object.values(R))])+'.\n'.repeat(60000)"""


def save(files):
    ok, bad = [], []
    for f in files:
        t = open(f).read()
        try:
            x = json.loads(t)
            t = x[0]["text"] if isinstance(x, list) else x
        except ValueError:
            pass
        if t.lstrip().startswith('"'):
            t = json.JSONDecoder().raw_decode(t[t.index('"'):])[0]
        for b in json.JSONDecoder().raw_decode(t[t.index("["):])[0]:
            try:
                items = json.JSONDecoder(strict=False).raw_decode(b[b.index("["):])[0]
            except ValueError as e:
                bad.append(("json", str(e), b[:80]))
                continue
            for d in items:
                i = d.get("_id")
                if i not in BY or os.path.exists(out(i)):
                    continue
                web = [u for u in (re.sub(r"^\[.*?\]\((.*)\)$", r"\1", str(u)) for u in d.get("_web") or []) if u.startswith("http")]
                miss = [k for k in NEED if k not in d]
                if not web or miss:
                    bad.append((i, "no _web" if not web else "missing", miss))
                    continue
                d["movement_40"] = [m for m in d["movement_40"] if m in MV]
                d.pop("_id"), d.pop("_web")
                s = BY[i]
                d.update(_id=i, _query=s["name"], _kind=s["kind"], _sources=s["sources"], _web=web, _author="gemini-web")
                json.dump(d, open(out(i), "w"), ensure_ascii=False, indent=1)
                ok.append(i)
    print("saved", len(ok), ok)
    print("bad", bad)
    print("left", [s["id"] for s in S if not os.path.exists(out(s["id"]))])


if __name__ == "__main__":
    if sys.argv[1] == "save":
        save(sys.argv[2:])
    else:
        todo = [s for s in S if not os.path.exists(out(s["id"]))]
        if len(sys.argv) > 3:
            todo = todo[int(sys.argv[2]):int(sys.argv[3])]
        lines = [f'- _id {s["id"]} / {s["kind"]} / "{s["name"]}" (참고: {s["hint"][:200]})' for s in todo]
        print(JS % (json.dumps(lines, ensure_ascii=False), json.dumps(head(), ensure_ascii=False)))
