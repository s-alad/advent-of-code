p: str = "roygbv"
r: int = 0
c: int = 0

with open("2.txt") as f: 
    instructions: str = f.read().strip()
    
for t in map(p.index, instructions):
    r += (t - c) % len(p) or len(p)
    c = t
    
print(r)