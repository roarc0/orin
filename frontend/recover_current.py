import json
import sys
import os

with open('/Users/roarc/.gemini/antigravity/brain/0a954ead-61be-4921-87bf-5696eeb2ffe1/.system_generated/logs/transcript.jsonl') as f:
    lines = f.readlines()

files = {}

# Only use the tools that successfully ran
for root, dirs, filenames in os.walk('src'):
    for name in filenames:
        path = os.path.join(root, name)
        rel_path = os.path.relpath(path, 'src')
        try:
            with open(path) as f: files[rel_path] = f.read()
        except: pass

for line in lines:
    if not line.strip(): continue
    try:
        data = json.loads(line)
        # Check if we hit the user saying "restore my code plz" to STOP applying patches
        if data.get('type') == 'USER_INPUT' and 'restore my code plz' in data.get('content', ''):
            break
            
        if data.get('type') == 'PLANNER_RESPONSE' and data.get('tool_calls'):
            for call in data['tool_calls']:
                args = call.get('args', call.get('arguments', {}))
                if isinstance(args, str):
                    try: args = json.loads(args)
                    except: pass
                
                if isinstance(args, dict) and 'TargetFile' in args and '/frontend/src/' in args['TargetFile']:
                    path = args['TargetFile'].replace('"', '').split('/frontend/src/')[1]
                    if 'write_to_file' in call['name']:
                        files[path] = args['CodeContent']
                    elif 'replace_file_content' in call['name'] or 'multi_replace_file_content' in call['name']:
                        chunks = args.get('ReplacementChunks', [args])
                        content = files.get(path, '')
                        if not content: continue
                        for chunk in chunks:
                            if 'TargetContent' not in chunk or chunk['TargetContent'] not in content: continue
                            content = content.replace(chunk['TargetContent'], chunk['ReplacementContent'])
                        files[path] = content
    except: pass

for p, c in files.items():
    out = 'rec_src/' + p
    os.makedirs(os.path.dirname(out), exist_ok=True)
    with open(out, 'w') as f: f.write(c)
