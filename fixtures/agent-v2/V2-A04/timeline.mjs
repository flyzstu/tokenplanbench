import { readFileSync } from 'node:fs';

const [start, end] = process.argv.slice(2).map(Number);
const intervals = JSON.parse(readFileSync(0, 'utf8'));
const busy = intervals.filter(([a, b]) => a >= start && b <= end).sort();
const busyMinutes = busy.reduce((total, [a, b]) => total + b - a, 0);
console.log(JSON.stringify({ busy, idle: [], busyMinutes }));
