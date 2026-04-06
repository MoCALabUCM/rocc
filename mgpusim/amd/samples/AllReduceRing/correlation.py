import math

# List of storage sizes in bytes
storage_sizes = [
1, 2, 4, 8, 16, 32, 64, 128, 256,
    6, 12, 24, 48, 96, 192
]

storage_sizes = [i * 1024 * 1024 for i in storage_sizes]  # Convert MB to bytes

def best_factor_pair(total_elements):
    """
    Given a total number of elements, find a pair (m, n) with m * n == total_elements
    such that the difference |m - n| is minimized.
    """
    # Start searching from the integer part of the square root and move downward.
    root = int(math.sqrt(total_elements))
    for m in range(root, 0, -1):
        if total_elements % m == 0:
            n = total_elements // m
            return m, n
    return None, None  # Should not happen if total_elements >= 1

# execute the cli with tmux
def exec_tmux_cmd(M, N, storage_size):
    """
    Execute a command in a new tmux window.
    """
    import subprocess
    cmd = "./AllReduceRing -M {} -N {} -gpus=1,2,3,4 -timing -report-all -metric-file-name={} -magic-memory-copy  2>&1 | tee {}.log".format(M, N, storage_size, storage_size)
    print("Executing command: ", cmd)
    subprocess.run(['tmux', 'new-session', '-d', '-s', "AllReduceRing_{}".format(storage_size), cmd])

# Process each storage size
for size_in_bytes in storage_sizes:
    total_elements = size_in_bytes // 4  # since each fp32 element takes 4 bytes
    m, n = best_factor_pair(total_elements)
    exec_tmux_cmd(m, n, size_in_bytes)