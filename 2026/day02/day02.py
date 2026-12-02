from collections import Counter

program = input()

colors = {'r': 1, 'v': 6, 'b': 5, 'g':4, 'y':3, 'o':2}
dist = 0
last = 'r'

# Part 2
counts = dict(Counter(program))
program = ''.join([(c * counts[c]) for c in colors.keys() if c in counts])
# ======

for i in program:
    step = colors[i] - colors[last]
    if step <= 0:
        step += 6

    dist += step
    last = i

print(dist)
