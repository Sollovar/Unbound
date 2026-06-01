from pathlib import Path
path = Path('internal/handlers/handlers.go')
lines = path.read_text(encoding='utf-8').splitlines()
for i in range(2048, 2068):
    print(f'{i+1}: {lines[i]}')
