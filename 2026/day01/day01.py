import sys
from collections import Counter
from math import prod


# print(prod([int(x) for (x, _) in Counter([num[:-1] for num in sys.stdin.readlines()]).most_common(3)]))

print(prod([int(x) for (x, _) in Counter([num[:-1] for num in sys.stdin.readlines()]).most_common()][-3:]))
