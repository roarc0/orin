import json
import sys
import os

with open('/Users/roarc/.gemini/antigravity/brain/7d1f2d5d-5dd6-4698-85d0-448554159621/.system_generated/logs/transcript.jsonl') as f:
    lines = f.readlines()

files = {}

for root, dirs, filenames in os.walk('rec_src'):
    for name in filenames:
        path = os.path.join(root, name)
        rel_path = os.path.relpath(path, 'rec_src')
        try:
            with open(path) as f: files[rel_path] = f.read()
        except: pass

for line in lines:
    if not line.strip(): continue
    try:
        data = json.loads(line)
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
                    elif 'replace_file_content' in call['name']:
                        chunks = args.get('ReplacementChunks', [args])
                        content = files[path]
                        for chunk in chunks:
                            clines = content.split('\n')
                            start = chunk['StartLine'] - 1
                            end = chunk['EndLine']
                            before = clines[:start]
                            after = clines[end:]
                            files[path] = '\n'.join(before + chunk['ReplacementContent'].split('\n') + after)
    except: pass

for p, c in files.items():
    out = 'rec_src/' + p
    os.makedirs(os.path.dirname(out), exist_ok=True)
    with open(out, 'w') as f: f.write(c)
