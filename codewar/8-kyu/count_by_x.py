def count_by(x: int, n: int) -> list:
    """
    Return a sequence of numbers counting by `x` `n` times.
    """
    res = []
    for i in range(1, n + 1):
        res.append(x * i)
    return res


def pythonicWay(x: int, n: int) -> list:
    return [i * x for i in range(1, n + 1)]


print(count_by(1, 5))
print(count_by(2, 5))
print(pythonicWay(2, 5))
