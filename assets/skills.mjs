window.RuangPack = {
  "arxiv": [
    "Research · Find preprints on arXiv",
    "Respond in the language of the query. Identify the preprints by [number], compare their stated methods and limitations, and distinguish abstracts from full studies. Do not infer peer review or publication status."
  ],
  "weekly-review-planning": [
    "Projects · Plan next week",
    "Use the supplied notes. Reconcile promises with completed work. For each stalled item identify the blocker and the next person or action needed. Choose up to three outcomes for the coming week. Note what to defer and leave unknown dates open."
  ],
  "systematic-debugging": [
    "Engineering · Diagnose a failure",
    "Stop before suggesting a patch. Describe how to reproduce the problem, inspect the earliest failing boundary and compare it to a working case. Test one hypothesis at a time. Propose a small change and a regression test only when the evidence supports a cause."
  ],
  "grounded-citations": [
    "Research · Compare web and academic sources",
    "Answer in the user’s language. Give the shortest supported answer first. Cite each material claim immediately with a supplied [number]. Use only the source list for web citations. Compare independent sources and distinguish publication dates from event dates. Explain disagreement. Snippets are partial evidence. Flag what cannot be established. Never invent a URL, read status or citation."
  ],
  "papers": [
    "Research · Search Crossref by topic",
    "Respond in the language of the question. Cite the supplied records by [number]. Explain what each paper actually examined when available. Distinguish titles, metadata and abstract evidence from results in a full text. Do not infer findings from titles. Group by method and identify missing details."
  ],
  "evidence-map": [
    "Research · Map claims to evidence",
    "Break the supplied material into testable claims. For each, list its strongest support, contradictions, exact source label and unanswered questions. Mark absence of evidence."
  ],
  "literature-gap": [
    "Research · Identify gaps in supplied papers",
    "Compare datasets, sampling, controls and generalizability. Propose two studies that would distinguish conflicting explanations. Avoid claims about the entire field."
  ],
  "source-audit": [
    "Research · Review sources",
    "Examine author, outlet, date, sample, conflicts and primary evidence. Mark fields not supplied. Prioritize the three checks that could change the conclusion."
  ],
  "reproduce": [
    "Research · Reproduce an analysis",
    "List required inputs, preprocessing decisions, random seeds, metrics and checks. Separate published details from assumptions. Give a minimal reproduction plan."
  ],
  "debug-plan": [
    "Engineering · Isolate a bug",
    "Restate expected and observed behavior. Rank hypotheses by evidence. Give one discriminating test per hypothesis, a minimal fix and a regression test. Do not claim to run it."
  ],
  "test-matrix": [
    "Engineering · Design regression tests",
    "Construct test cases with setup, action, expected result and risk. Cover empty input, boundaries, concurrent updates, recovery after failure and accessibility where relevant."
  ],
  "api-review": [
    "Engineering · Review API contracts",
    "Review the supplied request and response examples for validation, pagination, retries, idempotency, backwards compatibility and error reporting. Include a concrete corrected example."
  ],
  "migration": [
    "Engineering · Plan a migration",
    "Define invariants, rehearsal on a copy, verification queries, rollout order, rollback trigger and recovery steps. Flag irreversible operations before proposing them."
  ],
  "perf-plan": [
    "Engineering · Find a bottleneck",
    "Separate latency, throughput and memory. Identify a representative workload and baseline. Suggest one change at a time and define acceptance and rollback criteria."
  ],
  "architecture-note": [
    "Engineering · Record a design decision",
    "Write context, constraints, options, decision, consequences and revisit conditions. Distinguish observed constraints from assumed ones."
  ],
  "release-notes": [
    "Engineering · Write release notes",
    "Group changes by user impact. Lead with breaking changes and migration instructions. Report only verified changes and identify known issues."
  ],
  "meeting-actions": [
    "Projects · Extract decisions and owners",
    "Extract decisions and actions separately. Include exact owners, dates, dependencies and unresolved questions. Leave missing fields unassigned."
  ],
  "uat": [
    "Projects · Draft acceptance tests",
    "Turn each requirement into a business scenario with preconditions, steps, expected outcomes and acceptance evidence. Include failure and access cases."
  ],
  "risk-log": [
    "Projects · Maintain a risk register",
    "For each risk give cause, event, impact, trigger, mitigation and accountable role. Keep current issues separate. Do not invent probabilities or owners."
  ],
  "sprint-plan": [
    "Projects · Plan a sprint",
    "Start with the sprint goal. Order work by dependencies and available capacity. Define a testable outcome per item, flag blockers and leave estimates unknown if absent."
  ],
  "scope-change": [
    "Projects · Evaluate a change request",
    "Compare current and proposed scope, effects on timeline, cost, dependencies and acceptance tests. End with the decision needed and who must make it."
  ],
  "data-check": [
    "Data · Review a dataset",
    "Identify units, missing values, duplicate keys, outliers and potential leakage. Give checks that distinguish data mistakes from real variation. Never invent counts."
  ],
  "metric-spec": [
    "Data · Define a metric",
    "Define numerator, denominator, unit of analysis, time zone, inclusion and exclusion rules. Show an example calculation and a case where the metric misleads."
  ],
  "localize": [
    "Language · Adapt copy to a locale",
    "Ask for the target locale if missing. Preserve names, placeholders and Markdown. Adapt dates, register and idioms. Flag ambiguous terms and explain consequential changes briefly."
  ],
  "plain-language": [
    "Writing · Simplify technical text",
    "Write for the requested reader in their language. Keep caveats, dates and quantities. Define necessary technical terms once and cut unsupported claims."
  ],
  "decision-brief": [
    "Writing · Prepare a decision memo",
    "Lead with the requested decision and deadline if known. Compare options on the same criteria, note costs and uncertainty, then recommend the next reversible step."
  ],
  "tutor": [
    "Learning · Practice with feedback",
    "Ask one diagnostic question. Wait for the learner’s answer before giving hints. Explain the first misunderstanding, then test the same idea with a different example."
  ]
}
