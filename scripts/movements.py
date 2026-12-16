"""Generate original images for Korean contemporary art movements (movement-level, no artist imitation).
Usage: GEMINI_API_KEY=... python3 scripts/movements.py OUT_DIR  [SET=1|2]  (then gemini_batch.py OUT_DIR WORDS STYLES 0)"""
import json, os, sys, base64
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from gemini_batch import gemini, IMAGE_MODEL
SETS={}
SETS["1"]=[("단색화 경향","명화","a large abstract painting in the spirit of 1970s Korean Dansaekhwa: near-monochrome off-white and earth tones, layered hanji paper and oil, repetitive pressed or scraped marks, meditative surface texture, photographed flat in a gallery"),
("한국 실험미술 (1960–70년대)","공간·인테리어","a documentary-style photo of a late-1960s Korean experimental art installation: everyday objects (plastic tubes, newspapers, bricks) arranged on a bare concrete floor, raw and conceptual, black-and-white film grain"),
("민화의 현대적 재해석","일러스트","a contemporary painting reinterpreting Korean folk minhwa: a smiling tiger and magpie rendered in flat bold pop colors and clean outlines, playful modern composition, traditional mineral-pigment palette mixed with neon accents"),
("한국 미디어아트","공간·인테리어","an original contemporary media art installation in a dark gallery: dozens of small glowing screens and LED lines arranged like a constellation over a traditional Korean wooden frame, electronic light reflecting on the floor"),
("현대 수묵 추상","명화","a contemporary Korean ink-wash abstract painting: expansive white paper, a few explosive sumi-ink gestures with dry-brush texture and soft bleeding gradients, bold scale, minimal"),
("오방색 기하 추상","그래픽·포스터","a contemporary geometric abstract painting built from Korean obangsaek colors (blue, red, yellow, white, black) in interlocking blocks and stripes inspired by saekdong patterns, crisp edges, modern gallery work"),
("한지·물성 설치","공예","a contemporary installation of hand-made hanji paper: hundreds of crumpled and dyed paper forms suspended in a white room, translucent, soft diffused light, tactile and quiet"),
("옹기·흙의 현대 조각","공예","a contemporary sculpture installation using large Korean onggi earthenware jars stacked and cut open, combined with polished steel, earthy brown glaze against a clean white plinth, gallery photograph"),
("한글 타이포 아트","그래픽·포스터","an original conceptual artwork using Korean Hangul letters: oversized hand-carved Hangul consonants and vowels scattered and layered across a canvas, black ink and vermilion seal-red on cream, typographic rhythm"),
("K-컬처 신세대 회화","명화","a contemporary Korean pop painting by a young-generation style: glossy flat colors, Seoul convenience-store objects, smartphones and traditional celadon motifs collaged together, witty and saturated")]

SETS["2"]=[("민중미술 경향","명화","a contemporary painting in the spirit of 1980s Korean Minjung art: bold woodcut-like black outlines, crowds of workers and farmers, strong red and earth colors, expressive social-realist composition, printed texture"),
("조각보·보자기 추상","공예","a contemporary textile artwork inspired by Korean jogakbo patchwork wrapping cloth: translucent ramie squares in soft pastel and indigo stitched into an irregular grid, backlit by window light"),
("단청 패턴의 현대화","그래픽·포스터","a contemporary graphic artwork reinterpreting Korean dancheong temple paint patterns: repeating lotus and geometric bands in green, vermilion and cobalt, simplified into crisp flat vector shapes on a dark background"),
("분청사기의 현대 도예","공예","a contemporary ceramic vessel inspired by buncheong ware: grey stoneware with loose white slip brushstrokes and scratched lines, asymmetrical hand-built form, studio photograph on a linen backdrop"),
("한국 하이퍼리얼리즘","명화","a contemporary hyperrealist oil painting: a single glass of water and a crumpled hanji sheet on a plain table, extreme photographic detail, soft gallery light, quiet Korean sensibility"),
("한국 개념미술","사진","a documentary photograph of a Korean conceptual art piece: a white room with a single chair, a line of chalk text-free marks on the floor and a folded bojagi cloth, minimal and idea-driven"),
("한국 다큐멘터리 사진","사진","a black-and-white documentary street photograph of an old Seoul alley in the 1990s: hanok rooftops, laundry lines, a delivery bicycle, grainy film, humanist composition"),
("공공미술·벽화 마을","공간·인테리어","a photograph of a hillside Korean mural village: colorful hand-painted walls with flowers and fish motifs along narrow stairs, sea in the distance, bright afternoon sun"),
("웹툰·디지털 일러스트","일러스트","an original Korean webtoon-style digital illustration: a vertical-scroll panel of a young person on a rooftop in Seoul at dusk, clean line art, soft cel shading, cinematic pastel sky"),
("한국 현대 공예 디자인","제품","a contemporary Korean craft design product photo: a set of brass bangjja tableware and lacquered najeon mother-of-pearl tray, minimal styling on a stone surface, refined modern product shot")]

SETS["3"]=[("바우하우스","그래픽·포스터","an original Bauhaus-movement poster composition: primary red, yellow and blue circles, squares and triangles, black bars, strict asymmetric grid, sans-serif feel without readable text, off-white paper"),
("데 스테일","명화","an original abstract painting in the De Stijl movement: black horizontal and vertical lines dividing a white field into rectangles, a few blocks of pure red, yellow and blue"),
("러시아 구성주의","그래픽·포스터","an original Russian Constructivist-movement poster composition: diagonal red and black wedges, photomontage of a factory and a megaphone, dynamic angles, aged paper, no readable text"),
("다다 콜라주","일러스트","an original Dada-movement collage: torn newspaper fragments, mismatched vintage photographs, random stamps and mechanical diagrams glued chaotically, absurd and playful, no readable words"),
("초현실주의","명화","an original Surrealist-movement oil painting: a vast empty desert plain at dusk, a floating stone door, a giant pocket watch half-buried, long dreamlike shadows, impossible calm"),
("아르데코","공간·인테리어","an original Art Deco-movement interior: a 1920s hotel lobby with black marble, gold sunburst and chevron patterns, geometric brass lamps, symmetrical luxurious layout"),
("추상표현주의","명화","an original Abstract Expressionist-movement painting: huge energetic drips and splatters of black, white and ochre paint over raw canvas, gestural all-over composition"),
("팝아트","그래픽·포스터","an original Pop Art-movement artwork: a supermarket soup-can-like generic product repeated in a grid with Ben-Day halftone dots, flat saturated red, yellow and cyan, comic-book outlines, no brand names"),
("옵아트","그래픽·포스터","an original Op Art-movement painting: black and white wavy stripes and shrinking checkerboard that create a bulging optical illusion, crisp hard edges"),
("미니멀리즘","공간·인테리어","an original Minimalist-movement installation photo: identical rectangular steel boxes evenly spaced on a white gallery wall and polished concrete floor, industrial materials, silence"),
("멤피스 디자인","제품","an original Memphis Design-movement furniture product photo: a playful sideboard with terrazzo laminate, squiggle patterns, pastel pink, mint and black-and-white confetti print, geometric legs"),
("스위스 국제 타이포 양식","타이포","an original International Typographic Style composition: strict modular grid, large bold sans-serif letterforms as abstract shapes, flush-left blocks, black and red on white, no real words"),
("브루탈리즘 건축","건축","an original Brutalist-movement architecture photograph: massive raw board-marked concrete housing block with repeating deep window modules, dramatic overcast sky"),
("사이키델릭 포스터","일러스트","an original 1960s psychedelic-movement concert poster artwork: swirling melting organic shapes, vibrating complementary colors orange, purple and green, hand-drawn flowing lettering-like ornament without readable words")]
SETS["4"]=[("큐비즘","명화","an original Cubist-movement still life painting: a guitar, bottle and fruit bowl fractured into overlapping geometric facets seen from several viewpoints at once, muted ochre, grey and brown palette"),
("절대주의","명화","an original Suprematist-movement painting: a few floating black, red and yellow rectangles and a thin diagonal bar on a pure white field, weightless and non-objective"),
("미드센추리 모던","공간·인테리어","an original mid-century modern living room: teak sideboard, low walnut lounge chair with tapered legs, sunburst clock, mustard and olive textiles, large glass window to a garden"),
("스칸디나비안 디자인","제품","an original Scandinavian design product photo: pale birch wooden chair, wool throw, simple ceramic lamp, soft daylight, white walls, functional and cozy"),
("와비사비","공예","an original wabi-sabi still life: an irregular cracked tea bowl repaired with visible seams, rough clay, dried grass in a weathered vase, dim natural light, imperfect and quiet"),
("포스트모더니즘 건축","건축","an original postmodern architecture photograph: a playful building facade with an oversized broken pediment, pastel pink and teal columns, classical motifs exaggerated like a stage set"),
("해체주의 건축","건축","an original deconstructivist architecture photograph: fragmented tilted metal and glass volumes colliding at sharp angles, no right angles, dramatic sky"),
("그런지 타이포","타이포","an original 1990s grunge typography poster artwork: distorted, layered, photocopied letter fragments, scratched textures, overlapping columns, dark and noisy, no readable words"),
("Y2K 미학","그래픽·포스터","an original Y2K aesthetic graphic: glossy chrome blobs, iridescent bubbles, translucent plastic, baby blue and silver, futuristic optimism of 1999, no text or logos"),
("베이퍼웨이브","일러스트","an original vaporwave aesthetic artwork: a pink and teal sunset grid floor, a marble bust silhouette, palm trees, glitch scanlines and an old computer window frame, nostalgic and dreamy, no text or logos"),
("그래피티·스트리트 아트","일러스트","an original street art mural on a brick wall: wild-style abstract spray-paint shapes, drips, bold outlines and vivid colors, no readable words, not resembling any known artist"),
("키네틱 아트","공간·인테리어","an original kinetic art installation: delicate balanced metal arms with colored discs suspended from a gallery ceiling, gently moving, shadows on a white wall"),
("라이트 앤드 스페이스","공간·인테리어","an original Light and Space-movement installation: an empty room bathed in a soft gradient of colored light where corners disappear, perceptual and calm"),
("아르테 포베라","공예","an original Arte Povera-movement installation: humble materials like burlap sacks, raw wood, coal, glass shards and a live plant arranged on a gallery floor, poetic and raw")]
PREFIX={"1":"한국 현대미술 경향","2":"한국 현대미술 경향","3":"해외 사조","4":"해외 사조"}
out=sys.argv[1]; key=sys.argv[2] if len(sys.argv)>2 else "1"; M=SETS[key]; man=[]
for k,(mv,field,desc) in enumerate(M):
    p=("Create one original artwork image. "+desc+". It must be an original composition that does not copy or imitate any specific real artist or existing artwork. No text captions, no watermark.")
    try:
        res=gemini(IMAGE_MODEL,[{"text":p}],{"responseModalities":["TEXT","IMAGE"]})
        part=next(x for x in res["candidates"][0]["content"]["parts"] if "inlineData" in x)
        ext="png" if "png" in part["inlineData"].get("mimeType","") else "jpg"
        f=f"v{key}{k:02d}.{ext}"; open(os.path.join(out,f),"wb").write(base64.b64decode(part["inlineData"]["data"]))
        man.append(dict(file=f,field=field,source_type="생성 이미지",title=f"{PREFIX[key]} · {mv}",maker="Gemini (사조 기반 생성)",year="2026",license="AI 생성 (Gemini)",source_url=""))
        print("ok",mv,f)
    except Exception as e: print("FAIL",mv,e)
json.dump(man,open(os.path.join(out,"manifest.json"),"w"),ensure_ascii=False,indent=1)
