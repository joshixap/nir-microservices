"""Подбор одного порога по медианам и проверка на отложенных графах."""

import csv
import sys
from collections import defaultdict
from statistics import mean, median

from series import MODES, CASES


def load(paths):
    by_case = defaultdict(lambda: defaultdict(dict))
    features = {}
    for path in paths:
        with open(path, encoding="utf-8") as file:
            for row in csv.DictReader(file):
                group, shape = row["group"], row["shape"]
                fast, slow = int(row["fast"]), int(row["slow"])
                key = group, shape, fast, slow
                assert shape in CASES[group] and int(row["work"]) == 720
                x = {"width": int(row["width"]), "height": int(row["height"]),
                     "ratio": fast / slow, "parallelism": int(row["initial_work"]) / int(row["span"])}
                assert features.setdefault(key, x) == x
                times = by_case[key][row["strategy"]]
                r = int(row["round"])
                assert r not in times
                times[r] = float(row["elapsed_ms"])
    cases = []
    for key, modes in sorted(by_case.items()):
        assert set(modes) == set(MODES)
        assert all(set(times) == set(range(1, 11)) for times in modes.values())
        times = {m: median(modes[m].values()) for m in MODES}
        loss = {m: t / min(times.values()) - 1 for m, t in times.items()}
        cases.append((key, features[key], times, loss))
    return cases


def best(cases):
    return min(MODES, key=lambda mode: mean(c[3][mode] for c in cases))


def predict(rule, x):
    feature, threshold, low, high = rule
    return low if x[feature] <= threshold else high


def fit(train):
    fixed = best(train)
    candidates = [("width", 0, fixed, fixed)]
    for feature in train[0][1]:
        values = sorted({c[1][feature] for c in train})
        for left, right in zip(values, values[1:]):
            cut = (left + right) / 2
            low = [c for c in train if c[1][feature] <= cut]
            high = [c for c in train if c[1][feature] > cut]
            if min(len(low), len(high)) >= 6:
                candidates.append((feature, cut, best(low), best(high)))
    return min(candidates, key=lambda rule: mean(c[3][predict(rule, c[1])] for c in train))


def report(cases):
    train = [c for c in cases if c[0][0] == "train"]
    test = [c for c in cases if c[0][0] == "test"]
    rule = fit(train)
    print("rule", rule, "baseline", best(train))
    for group in (train, test):
        print(group[0][0][0], len(group))
        for mode in MODES + ["rule"]:
            errors = [loss[predict(rule, x) if mode == "rule" else mode] for _, x, _, loss in group]
            print(mode, "mean loss %.2f%%" % (100 * mean(errors)), "exact", errors.count(0),
                  "within 3%", sum(e <= .03 for e in errors), "worst %.2f%%" % (100 * max(errors)))
    for speed in sorted({c[0][2] for c in test}):
        subset = [c for c in test if c[0][2] == speed]
        print("fast", speed, "mean loss %", *(round(100 * mean(c[3][m] for c in subset), 2) for m in MODES))
    for key, x, times, loss in test:
        choice = predict(rule, x)
        print(key[1], key[2], choice, min(times, key=times.get), "%.2f%%" % (100 * loss[choice]),
              *(round(times[m], 2) for m in MODES))


if __name__ == "__main__":
    report(load(sys.argv[1:]))
