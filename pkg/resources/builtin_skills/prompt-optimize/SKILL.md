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
