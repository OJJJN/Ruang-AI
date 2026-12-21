# Hermes Agent credits

Ruang AI combines its own Go runner with five text workflows adapted from [Nous Research’s Hermes Agent](https://github.com/NousResearch/hermes-agent/tree/02b8f3353462c1c459ea987b9c665aba91518ca3). This is an independent integration. Windows setup includes a private copy of Python and the Hermes runtime. Users supply their own credentials.

## Included workflows

The following instructions were adapted from MIT-licensed SKILL.md files. We kept their procedures, shortened examples and replaced tool access and external writes with local drafting from supplied text. The [MIT license and original notice](HERMES-LICENSE.txt) ship with the installer. Original file hashes are recorded in [the embedded instructions](assets/hermes-local.mjs).

| Upstream skill | Author | Local use |
| --- | --- | --- |
| [one-three-one-rule 1.0.0](https://github.com/NousResearch/hermes-agent/blob/02b8f3353462c1c459ea987b9c665aba91518ca3/optional-skills/communication/one-three-one-rule/SKILL.md) | Willard Moore | 1-3-1 decision briefs: problem, three options, one pick. |
| [social-media-content-calendar 0.1.0](https://github.com/NousResearch/hermes-agent/blob/02b8f3353462c1c459ea987b9c665aba91518ca3/optional-skills/creative/social-media-content-calendar/SKILL.md) | Ben Barclay (benbarclay), Hermes Agent | Plan multi-platform social campaigns: briefs to posting. |
| [document-to-action-items 0.1.0](https://github.com/NousResearch/hermes-agent/blob/02b8f3353462c1c459ea987b9c665aba91518ca3/skills/productivity/document-to-action-items/SKILL.md) | Ben Barclay (benbarclay), Hermes Agent | Extract cited obligations, deadlines, tasks from documents. |
| [meeting-action-items 0.1.0](https://github.com/NousResearch/hermes-agent/blob/02b8f3353462c1c459ea987b9c665aba91518ca3/skills/productivity/meeting-action-items/SKILL.md) | Ben Barclay (benbarclay), Hermes Agent | Turn meeting notes into cited decisions, owners, tickets. |
| [weekly-review-planning 0.1.0](https://github.com/NousResearch/hermes-agent/blob/02b8f3353462c1c459ea987b9c665aba91518ca3/skills/productivity/weekly-review-planning/SKILL.md) | Ben Barclay (benbarclay), Hermes Agent | Weekly reset: commitments, stalled work, next-week plan. |

## Other references

The [bundled Python runtime](https://github.com/NousResearch/hermes-agent/tree/v1.0.8) and 185 indexed guides use Hermes Agent v1.0.8. The release build verifies the source archive. The guide loader checks each Markdown file against the embedded SHA-256 index before preview. Individual guide terms and dependencies apply. The five adapted workflows above keep their original attribution.

The local implementations of grounded citations, arXiv lookup and systematic debugging follow ideas from [grounded-citations](https://github.com/NousResearch/hermes-agent/blob/02b8f3353462c1c459ea987b9c665aba91518ca3/skills/research/grounded-citations/SKILL.md), [arxiv](https://github.com/NousResearch/hermes-agent/blob/02b8f3353462c1c459ea987b9c665aba91518ca3/skills/research/arxiv/SKILL.md) and [systematic-debugging](https://github.com/NousResearch/hermes-agent/blob/02b8f3353462c1c459ea987b9c665aba91518ca3/skills/software-development/systematic-debugging/SKILL.md). Search uses Ruang AI's own HTTP clients and does not run upstream scripts. No endorsement is implied.
