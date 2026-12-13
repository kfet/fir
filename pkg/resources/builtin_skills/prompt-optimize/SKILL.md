---
builtin: true
name: prompt-optimize
description: "Load each time you write or fix text that a model reads as instructions: prompts, system prompt lines, tool and skill descriptions, skills, AGENTS.md, lessons, briefs."
---

# Optimize a prompt
Pick text by measured results, not judgement.
- Write 4+ short versions that give facts the model can use, not commands.
- Benchmark them with autoresearch-create: real `fir -p` agents, tools on, the text where it lives, cheapest current model, should/edge/should-not tasks, 3+ runs each. Metric: pass rate.
- Keep the best pass rate; tie -> fewer words. Report the table.
- Before you call the winner done, run it on a design grid: 2+ task wordings x 2+ task sets (same kinds, new questions) x 2+ models. Report "holds in k of n cells", not one pass rate. Seed re-runs rarely flip a result; a changed wording, task set or model often does (arXiv 2612.15599: design changes reversed 13-81% of conclusions, seeds none).
