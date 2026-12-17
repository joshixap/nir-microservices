"""Сравнение расписаний при постоянном объёме работы и суммарной скорости."""

import argparse
import csv
import json
import random
from pathlib import Path
from urllib.request import Request, urlopen

MODES = ["topo", "tail", "longest", "adaptive"]
CASES = {
    "train": {
        "pair": [[1], [1]], "three": [[1]] * 3, "six": [[1]] * 6,
        "ascending": [[1], [2], [4], [8]], "descending": [[8], [4], [2], [1]],
        "deep": [[3], [1, 1, 1, 1, 1]], "reverse": [[1, 1, 1, 1, 1], [3]],
        "mixed": [[2], [3], [1, 2, 1, 2]], "late": [[1], [1, 1]],
        "retry": [[1], [1, 1]], "retry_short": [[2], [2, 1]],
        "parallel": [[1, 1, 1]] * 3,
    },
    "test": {
        "five": [[1]] * 5, "uneven": [[1], [1], [3], [2], [7]],
        "stair": [[1], [1, 1], [1, 1, 1], [1, 1, 1, 1]],
        "split": [[4], [1, 1, 1, 1, 1, 1], [2]],
        "retry_long": [[2], [1, 2, 1]], "retry_first": [[2], [1, 2, 1]],
        "twins": [[1, 2]] * 4, "offset": [[6], [1, 1, 1, 1], [1]],
    },
}


def task(name, branches, budget):
    nodes = [{"Work": 0, "Parents": []}]
    ends = []
    for branch in branches:
        parent = 0
        for weight in branch:
            nodes.append({"Work": weight, "Parents": [parent]})
            parent = len(nodes) - 1
        ends.append(parent)
    nodes.append({"Work": 0, "Parents": ends})
    repeats = {}
    if name.startswith("retry"):
        target = 1 if name in ("retry_first", "retry_short") else ends[-1]
        repeats[target] = 1
    total = sum(v["Work"] for v in nodes) + sum(nodes[i]["Work"] for i in repeats)
    unit = budget // (total + 2)
    for v in nodes[1:-1]:
        v["Work"] *= unit
    nodes[0]["Work"] = unit
    nodes[-1]["Work"] = budget - unit * (total + 1)
    return {"Nodes": nodes, "Retries": repeats}


def series(args):
    rng = random.Random(17)
    cases = [(group, name, task(name, branches, args.work))
             for group, shapes in CASES.items() for name, branches in shapes.items()]
    if args.pair:
        branches = [[2], [1, 1, 2]]
        cases = [("pair", name, task(name, branches, args.work))
                 for name in ("retry_first", "retry_long")]
        assert cases[0][2]["Nodes"] == cases[1][2]["Nodes"]
    with args.output.open("x", newline="", encoding="utf-8") as file:
        writer = csv.writer(file, lineterminator="\n")
        writer.writerow("group,shape,round,fast,slow,width,height,span,initial_work,work,bound_ms,strategy,elapsed_ms".split(","))
        for r in range(1, 11):
            rng.shuffle(cases)
            for group, name, data in cases:
                for mode in rng.sample(MODES, len(MODES)):
                    payload = json.dumps(dict(data, Strategy=mode)).encode()
                    req = Request(args.url + "/run", payload, {"Content-Type": "application/json"})
                    with urlopen(req, timeout=95) as response:
                        result = json.load(response)
                    a = result["Initial"]
                    assert result["Actual"]["Work"] == args.work
                    writer.writerow([group, name, r, *result["Speeds"], a["Width"], a["Height"],
                                     a["Span"], a["Work"], args.work, result["BoundMS"], mode,
                                     round(result["ElapsedMS"], 4)])
            file.flush()
            print(args.output, r, flush=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("output", type=Path)
    parser.add_argument("--url", default="http://127.0.0.1:18080")
    parser.add_argument("--work", type=int, default=720)
    parser.add_argument("--pair", action="store_true")
    series(parser.parse_args())
