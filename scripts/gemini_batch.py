"""Generate design-reference images and suggest candidate words with Gemini.

Usage: GEMINI_API_KEY=... python3 scripts/gemini_batch.py IMG_DIR WORDS_JSON STYLES_JSON N_GENERATE
IMG_DIR holds manifest.json from collect.py. Adds N generated images to it, then asks
Gemini for a field and 11 candidate words for every image, writing manifest.json back.
"""
import base64, json, os, random, sys, urllib.request

TEXT_MODEL, IMAGE_MODEL = "gemini-3.5-flash", "gemini-3.1-flash-image"
FIELD_EN = {"로고": "logo mark", "그래픽·포스터": "graphic poster", "타이포": "typographic composition",
            "웹·UI": "website landing page", "제품": "product design object", "패키지": "packaging design",
            "공간·인테리어": "interior space", "건축": "building architecture", "패션": "fashion outfit",
            "일러스트": "illustration", "공예": "craft object", "사진": "art photograph", "명화": "painting"}


def gemini(model, parts, cfg):
    req = urllib.request.Request(
        f"https://generativelanguage.googleapis.com/v1beta/models/{model}:generateContent",
        data=json.dumps({"contents": [{"parts": parts}], "generationConfig": cfg}).encode(),
        headers={"x-goog-api-key": os.environ["GEMINI_API_KEY"], "Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=180) as r:
        return json.loads(r.read())


def main(d, words_path, styles_path, n):
    man = json.load(open(os.path.join(d, "manifest.json")))
    words = [w for w, _ in json.load(open(words_path))]
    styles = json.load(open(styles_path))  # id, name_ko, name_en, era, region, mood, ...
    for k in range(n):
        field, s = random.choice(list(FIELD_EN)), random.choice(styles)
        prompt = (f"Create one original design reference image: a {FIELD_EN[field]} in the {s[2]} style, "
                  f"mood: {s[5]}. Show the design itself, well lit, no captions, no watermarks, "
                  "no real brand logos, no real people.")
        try:
            res = gemini(IMAGE_MODEL, [{"text": prompt}], {"responseModalities": ["TEXT", "IMAGE"]})
            part = next(p for p in res["candidates"][0]["content"]["parts"] if "inlineData" in p)
        except Exception as e:
            print("generate failed", e); continue
        ext = "png" if "png" in part["inlineData"]["mimeType"] else "jpg"
        name = f"gen{k:02d}.{ext}"
        open(os.path.join(d, name), "wb").write(base64.b64decode(part["inlineData"]["data"]))
        man.append({"file": name, "field": field, "source_type": "생성 이미지", "title": f"{s[1]} × {field}",
                    "maker": "Gemini", "year": "2026", "license": "AI 생성 (Gemini)", "source_url": ""})
        print("generated", name, field, s[1])
    fields = list(FIELD_EN)
    for e in man:
        if e.get("words"):
            continue
        data = open(os.path.join(d, e["file"]), "rb").read()
        mt = "image/png" if e["file"].endswith("png") else "image/jpeg"
        prompt = ("디자인 어휘 데이터를 모으고 있습니다. 첨부 이미지를 보고 아래 단어 목록에서 이 이미지를 설명할 가능성이 높은 단어 8개와, "
                  "맞을 수도 아닐 수도 있어 경계를 시험할 단어 3개를 고르세요. 목록에 꼭 필요한 단어가 없으면 새 한국어 단어를 최대 2개 섞어도 됩니다. "
                  f"분야는 다음 중 하나로 고르세요: {', '.join(fields)}\n단어 목록: {', '.join(words)}\n"
                  'JSON으로만 답하세요: {"field":"...","words":["..."]}')
        try:
            res = gemini(TEXT_MODEL, [{"text": prompt}, {"inline_data": {"mime_type": mt, "data": base64.b64encode(data).decode()}}],
                         {"responseMimeType": "application/json"})
            txt = next(p["text"] for p in res["candidates"][0]["content"]["parts"] if "text" in p)
            v = json.loads(txt)
            e["words"] = [str(w) for w in v.get("words", [])][:12]
            if v.get("field") in fields and e["source_type"] == "생성 이미지":
                e["field"] = v["field"]
        except Exception as ex:
            print("suggest failed", e["file"], ex)
    json.dump(man, open(os.path.join(d, "manifest.json"), "w"), ensure_ascii=False, indent=1)
    print(sum(1 for e in man if e.get("words")), "of", len(man), "have words")


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2], sys.argv[3], int(sys.argv[4]))
