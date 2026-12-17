"""스터디 엑셀의 수식 값을 계산해 파일에 채워 넣는다 (LibreOffice·Excel 없이).
지원: COUNTA, COUNTIF(일치·"?*"), SUM, IF(셀=값,참,거짓). 모르는 수식이 나오면 멈춘다.
사용: python3 scripts/study/recalc.py exports/design_agent_study.xlsx
"""
import re, shutil, sys, zipfile
from xml.sax.saxutils import escape
import openpyxl


def compute(path):
    wb = openpyxl.load_workbook(path)
    memo = {}

    def cell(ws, ref):
        v = wb[ws][ref.replace('$', '')].value
        if isinstance(v, str) and v.startswith('='):
            k = (ws, ref.replace('$', ''))
            if k not in memo:
                memo[k] = ev(ws, v[1:])
            return memo[k]
        return v

    def rng(ws, ref):
        if '!' in ref:
            ws, ref = ref.rsplit('!', 1)
            ws = ws.strip("'")
        return [cell(ws, c.coordinate) for row in wb[ws][ref.replace('$', '')] for c in row]

    def ev(ws, e):
        e = e.strip()
        if re.fullmatch(r'".*?"', e): return e[1:-1]
        if re.fullmatch(r'-?\d+', e): return int(e)
        if re.fullmatch(r'\$?[A-Z]+\$?\d+', e): return cell(ws, e)
        m = re.fullmatch(r'IF\((\$?[A-Z]+\$?\d+)=("[^"]*"|\d+),(.+)\)', e)
        if m:
            rest, depth, q = m[3], 0, False
            for i, ch in enumerate(rest):
                if ch == '"': q = not q
                elif not q and ch in '()': depth += 1 if ch == '(' else -1
                elif not q and depth == 0 and ch == ',': break
            a, b = cell(ws, m[1]), ev(ws, m[2])
            return ev(ws, rest[:i] if (a == b or (a is None and b in ('', 0))) else rest[i + 1:])
        m = re.fullmatch(r'COUNTA\(([^()]+)\)', e)
        if m: return sum(v is not None for v in rng(ws, m[1]))
        m = re.fullmatch(r'SUM\(([^()]+)\)', e)
        if m: return sum(v for v in rng(ws, m[1]) if isinstance(v, (int, float)))
        m = re.fullmatch(r'COUNTIF\(([^,]+),(.+)\)', e)
        if m:
            c = ev(ws, m[2])
            if c == '?*': return sum(isinstance(v, str) and v != '' for v in rng(ws, m[1]))
            if isinstance(c, str) and re.search(r'[*?~]|^[<>=]', c): raise ValueError('지원하지 않는 조건: ' + c)
            f = lambda v: v.lower() if isinstance(v, str) else v
            return sum(v is not None and f(v) == f(c) for v in rng(ws, m[1]))
        raise ValueError('지원하지 않는 수식: ' + e)

    return {w.title: {c.coordinate: cell(w.title, c.coordinate) for row in w.iter_rows() for c in row
                      if isinstance(c.value, str) and c.value.startswith('=')} for w in wb}, wb


def main(path):
    vals, wb = compute(path)
    tmp = path + '.tmp'
    n = 0
    with zipfile.ZipFile(path) as zi, zipfile.ZipFile(tmp, 'w', zipfile.ZIP_DEFLATED) as zo:
        for it in zi.infolist():
            data = zi.read(it.filename)
            m = re.fullmatch(r'xl/worksheets/sheet(\d+)\.xml', it.filename)
            if m:
                v = vals[wb.sheetnames[int(m[1]) - 1]]  # openpyxl은 시트 순서대로 번호를 붙인다

                def put(x):
                    nonlocal n
                    val = v[x[1]]
                    attrs = re.sub(r' t="\w+"', '', x[2]) + (' t="str"' if isinstance(val, str) else '')
                    n += 1
                    return f'<c r="{x[1]}"{attrs}>{x[3]}<v>{escape(str(val))}</v></c>'
                data = re.sub(r'<c r="([A-Z]+\d+)"([^>]*)>(<f>.*?</f>)(?:<v\s*/>|<v>.*?</v>)?</c>', put, data.decode()).encode()
            zo.writestr(it, data)
    assert n == sum(map(len, vals.values())), '채우지 못한 수식이 있음'
    shutil.move(tmp, path)
    print('수식', n, '개 계산 완료')


if __name__ == '__main__':
    main(sys.argv[1])
