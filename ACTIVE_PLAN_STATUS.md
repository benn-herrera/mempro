# Status — first runnable demo

## Status

| Package | State | Rating | Lifetime | Dispatch | Notes |
|---|---|---|---|---|---|
| P1 | landed | expert | shipped | ab598100de30f1242 |  |
| P2 | landed | expert | transient | a3334469e0cd6abe0 |  |
| P3 | landed | expert | shipped | a910fcf7df90b1c29 |  |
| P4 | landed | expert | shipped | a9e2d8978b6e2ec46 a9fff1858b0cb703f a70d737dca7daf97a |  |
| P5 | landed | expert | shipped | a762aa7d0c930581c a9cfead86771ff4db |  |
| P6 | landed | expert | shipped | a1c0404ac1eeeace3 ad6c675658b573d2b |  |
| P7 | landed | expert | persistent | a4bbc0705e785e0b1 a1b226c53d8190c2d a7da8c8db9d029111 a8ba9f54801d500a0 ada35b9c7ddb3ead1 |  |
| P8 | landed | expert | persistent | aecd6ecce421ed2d9 aa2b41beff92f8339 | burndown items P9–P18 drafted from ACTIVE_PLAN_REVIEW.md groups I1–I13; D1–D7 held for the next design |
| P4b | landed | expert | shipped | a20c8134a13c0e6b4 a20b5f2de947f63a3 afb84972c061370ac |  |
| P9 | landed | expert | shipped | a70158724207b1612 a5bc8e668d98cf60d | image media parts travel as handles; plugin-test target and tests added |
| P10 | landed | expert | shipped | a6c17ecdbc96d84fe a9bca677670ff41fa | composed answers keep empty fields; events stamped with load, retried when unanswered, deduplicated by the service |
| P11 | landed | expert | shipped | ab90ab912eddd4252 | refusal cause and restart warning logged; prompts retire in service registration order |
| P12 | landed | expert | shipped | aaca7205b934356b1 a9b1686af1c3f08ea | index builds degraded on per-thread failure; rebuild or catch-up on every attach with backoff |
| P13 | landed | expert | shipped | a68ad3ef584a03388 a9593299f9c8fdf85 | query embedding keeps the newest 8000 bytes; recall.query-embed logs time and outcome; plugin bounds embed calls at 120 s |
| P14 | landed | expert | shipped | ae63330a3840ad543 a81442edfc6fd7d44 | plugin retries setup and re-runs it when the host channel ends; no-route reported as no-route; version warning once per version |
| P15 | landed | expert | shipped | a2f988056b48d5680 | model.request-usage per step; ceiling check reads the largest step; window at or below the reserve refused; hook-slow and refusal envelope fields logged |
| P16 | landed | expert | shipped | a927a0ca25a49325c | URLs and paths stop at markdown delimiters; a hex ID needs a letter a–f; 1d sim baseline re-recorded (one fewer extracted symbol) |
| P18 | dispatchable | expert | shipped |  |  |
| P17 | landed | expert | persistent | a24c1199ecef9c3d3 af642bb23d58dccc1 a308f030712f91bba | demo findings and D1–D7 filed in ROADMAP; ARCHITECTURE-only Not built marker in CONVENTIONS; SPEC not-built statements removed except §1.4 |
