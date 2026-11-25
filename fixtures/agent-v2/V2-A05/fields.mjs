import { readFileSync } from 'node:fs';

const record = readFileSync(0, 'utf8').trim();
const entries = record.split('|').map(field => field.split('='));
console.log(JSON.stringify(Object.fromEntries(entries)));
