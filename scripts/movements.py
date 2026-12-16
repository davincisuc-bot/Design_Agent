"""Generate original images for Korean contemporary art movements (movement-level, no artist imitation).
Usage: GEMINI_API_KEY=... python3 scripts/movements.py OUT_DIR  (then gemini_batch.py OUT_DIR WORDS STYLES 0)"""
import json, os, sys, base64
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from gemini_batch import gemini, IMAGE_MODEL
M=[("단색화 경향","명화","a large abstract painting in the spirit of 1970s Korean Dansaekhwa: near-monochrome off-white and earth tones, layered hanji paper and oil, repetitive pressed or scraped marks, meditative surface texture, photographed flat in a gallery"),
("한국 실험미술 (1960–70년대)","공간·인테리어","a documentary-style photo of a late-1960s Korean experimental art installation: everyday objects (plastic tubes, newspapers, bricks) arranged on a bare concrete floor, raw and conceptual, black-and-white film grain"),
("민화의 현대적 재해석","일러스트","a contemporary painting reinterpreting Korean folk minhwa: a smiling tiger and magpie rendered in flat bold pop colors and clean outlines, playful modern composition, traditional mineral-pigment palette mixed with neon accents"),
("한국 미디어아트","공간·인테리어","an original contemporary media art installation in a dark gallery: dozens of small glowing screens and LED lines arranged like a constellation over a traditional Korean wooden frame, electronic light reflecting on the floor"),
("현대 수묵 추상","명화","a contemporary Korean ink-wash abstract painting: expansive white paper, a few explosive sumi-ink gestures with dry-brush texture and soft bleeding gradients, bold scale, minimal"),
("오방색 기하 추상","그래픽·포스터","a contemporary geometric abstract painting built from Korean obangsaek colors (blue, red, yellow, white, black) in interlocking blocks and stripes inspired by saekdong patterns, crisp edges, modern gallery work"),
("한지·물성 설치","공예","a contemporary installation of hand-made hanji paper: hundreds of crumpled and dyed paper forms suspended in a white room, translucent, soft diffused light, tactile and quiet"),
("옹기·흙의 현대 조각","공예","a contemporary sculpture installation using large Korean onggi earthenware jars stacked and cut open, combined with polished steel, earthy brown glaze against a clean white plinth, gallery photograph"),
("한글 타이포 아트","그래픽·포스터","an original conceptual artwork using Korean Hangul letters: oversized hand-carved Hangul consonants and vowels scattered and layered across a canvas, black ink and vermilion seal-red on cream, typographic rhythm"),
("K-컬처 신세대 회화","명화","a contemporary Korean pop painting by a young-generation style: glossy flat colors, Seoul convenience-store objects, smartphones and traditional celadon motifs collaged together, witty and saturated")]
out=sys.argv[1]; man=[]
for k,(mv,field,desc) in enumerate(M):
    p=("Create one original artwork image. "+desc+". It must be an original composition that does not copy or imitate any specific real artist or existing artwork. No text captions, no watermark.")
    try:
        res=gemini(IMAGE_MODEL,[{"text":p}],{"responseModalities":["TEXT","IMAGE"]})
        part=next(x for x in res["candidates"][0]["content"]["parts"] if "inlineData" in x)
        ext="png" if "png" in part["inlineData"].get("mimeType","") else "jpg"
        f=f"v{k:02d}.{ext}"; open(os.path.join(out,f),"wb").write(base64.b64decode(part["inlineData"]["data"]))
        man.append(dict(file=f,field=field,source_type="생성 이미지",title=f"한국 현대미술 경향 · {mv}",maker="Gemini (사조 기반 생성)",year="2026",license="AI 생성 (Gemini)",source_url=""))
        print("ok",mv,f)
    except Exception as e: print("FAIL",mv,e)
json.dump(man,open(os.path.join(out,"manifest.json"),"w"),ensure_ascii=False,indent=1)
