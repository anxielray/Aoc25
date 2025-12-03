# Save this as count_zero_rotations.py and run with: python count_zero_rotations.py input.txt
# where input.txt contains one rotation per line, e.g. "L68"

import sys

def count_zero_rotations(lines):
    pos = 50
    zeros = 0
    for line in lines:
        line = line.strip()
        if not line:
            continue
        dir_char = line[0].upper()
        dist = int(line[1:])
        if dir_char == 'L':
            pos = (pos - dist) % 100
        elif dir_char == 'R':
            pos = (pos + dist) % 100
        else:
            raise ValueError(f"Unexpected direction: {dir_char} in line {line!r}")
        if pos == 0:
            zeros += 1
    return zeros

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("Usage: python count_zero_rotations.py input.txt")
        sys.exit(1)
    with open(sys.argv[1], 'r') as f:
        lines = f.readlines()
    print(count_zero_rotations(lines))
