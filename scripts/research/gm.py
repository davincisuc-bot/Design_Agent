import json, os, urllib.request, time, re
import os
KEY=os.environ.get('GEMINI_API_KEY') or open(os.environ.get('GEMINI_KEY_FILE', '.gk')).read().strip()
def ask(prompt, search=True, model="gemini-3.5-flash", tries=3):
    body={"contents":[{"parts":[{"text":prompt}]}],"generationConfig":{"temperature":0.3}}
    if search: body["tools"]=[{"google_search":{}}]
    else: body["generationConfig"]["responseMimeType"]="application/json"
    for t in range(tries):
        try:
            req=urllib.request.Request(f"https://generativelanguage.googleapis.com/v1beta/models/{model}:generateContent",
                data=json.dumps(body).encode(),headers={"x-goog-api-key":KEY,"Content-Type":"application/json"})
            r=json.loads(urllib.request.urlopen(req,timeout=240).read())
            c=r["candidates"][0]
            txt="".join(p.get("text","") for p in c["content"]["parts"])
            m=re.search(r"\{.*\}|\[.*\]",txt,re.S)
            data=json.loads(m.group(0))
            src=[ch.get("web",{}).get("uri","") for ch in c.get("groundingMetadata",{}).get("groundingChunks",[])]
            titles=[ch.get("web",{}).get("title","") for ch in c.get("groundingMetadata",{}).get("groundingChunks",[])]
            return data, titles
        except Exception as e:
            print("retry",t,repr(e)[:200]); time.sleep(5*(t+1))
    return None, []
