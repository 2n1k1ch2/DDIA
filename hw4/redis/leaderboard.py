import socket
import time

def command(*args):
    parts = [str(x).encode() for x in args]
    return b'*%d\r\n' % len(parts) + b''.join(b'$%d\r\n%s\r\n' % (len(p), p) for p in parts)

def read(f):
    line = f.readline()
    if not line:
        raise RuntimeError('Redis connection closed')
    if line[:1] == b'-':
        raise RuntimeError(line.decode().strip())
    if line[:1] == b'*':
        return [read(f) for _ in range(int(line[1:]))]
    if line[:1] == b'$':
        n = int(line[1:])
        if n < 0: return None
        data = f.read(n); f.read(2)
        return data.decode()
    return line[1:].strip().decode()

with socket.create_connection(('redis', 6379), timeout=30) as sock:
    f = sock.makefile('rb')
    start = time.monotonic()
    for batch in range(10):
        # Fixed member scores make repeated runs reproducible without deleting keys.
        sock.sendall(b''.join(command('ZADD', 'leaderboard', i % 10000, 'user:' + str(i % 1000)) for i in range(batch * 1000, (batch + 1) * 1000)))
        for _ in range(1000): read(f)
    elapsed = time.monotonic() - start
    sock.sendall(command('ZCARD', 'leaderboard'))
    players = read(f)
    sock.sendall(command('ZREVRANGE', 'leaderboard', 0, 9, 'WITHSCORES'))
    top = read(f)
    print(f'operations=10000 players={players} seconds={elapsed:.3f} ops_per_second={10000/elapsed:.0f}')
    print('top 10:')
    for i in range(0, len(top), 2): print(top[i], top[i+1])
