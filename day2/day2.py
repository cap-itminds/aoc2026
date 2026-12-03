counts = {
    "r": 0,
    "o": 0,
    "y": 0,
    "g": 0,
    "b": 0,
    "v": 0
}

file = open('./day2.txt', 'r')
dist = 0
while 1:
    char = file.read(1)
    if not char or char == '\n':
        break
    counts[char] += 1

file.close()


print(counts)

dist = counts['r'] * 6
rem = 0

for k in ['v', 'b', 'g', 'y', 'o']:
    if counts[k] > 0:
        dist += 5 - rem
        dist += (counts[k] - 1) * 6
        rem = 0
    else:
        rem += 1

print(dist)
