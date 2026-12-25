with open("1.txt") as f: 
    l: list[int] = [int(x) for x in f.read().split()]
s: list[int] = sorted(set(l), key=l.count, reverse=True)
print(s[0] * s[1] * s[2], s[-1] * s[-2] * s[-3], sep="\n")