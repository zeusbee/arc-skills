import { strict as assert } from "node:assert";

type RetryLimit = number | null | undefined;

function retriesBefore(value: RetryLimit): number {
  return value || 3;
}

function retriesAfter(value: RetryLimit): number {
  return value ?? 3;
}

const cases: [RetryLimit, number, number][] = [
  [0, 3, 0],
  [undefined, 3, 3],
  [null, 3, 3],
  [2, 2, 2],
];
for (const [input, original, expected] of cases) {
  assert.equal(retriesBefore(input), original);
  assert.equal(retriesAfter(input), expected);
}
console.log(`explicit zero: before=${retriesBefore(0)}, after=${retriesAfter(0)}`);
