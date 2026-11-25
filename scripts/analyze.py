#!/usr/bin/env python3
import json, statistics, sys
from collections import defaultdict
rows = [json.loads(line) for line in open(sys.argv[1], encoding='utf-8')]
groups = defaultdict(list)
for row in rows: groups[row['plan']].append(row)
for plan, values in sorted(groups.items()):
    scores = [r['score'] for r in values if r.get('score') is not None]
    latencies = [r['latency_ms'] for r in values]
    print(json.dumps({'plan': plan, 'tasks': len(values), 'success_rate': sum(r['success'] for r in values) / len(values), 'average_score': statistics.mean(scores) if scores else None, 'median_latency_ms': statistics.median(latencies)}, ensure_ascii=False))
