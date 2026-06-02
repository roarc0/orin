import os

for root, dirs, files in os.walk('rec_src'):
    for name in files:
        path = os.path.join(root, name)
        try:
            with open(path, 'r') as f:
                content = f.read()
            if 'The following is an <EPHEMERAL_MESSAGE>' in content:
                content = content.split('The following is an <EPHEMERAL_MESSAGE>')[0]
                with open(path, 'w') as f:
                    f.write(content)
        except Exception as e:
            pass
