# Learned Rules

[LEARN] Architecture: Prefer explicit, readable implementations over generic abstractions and loops when humans will maintain the code.
Mistake: Optimized for encapsulation and reuse before optimizing for human readability and ownership.
Correction: Use straightforward files, named methods, and visible control flow unless an abstraction provides a clear human benefit.

[LEARN] Context: Before architectural changes, ask targeted questions and present viable options with pros and cons.
Mistake: Made architectural choices without first aligning on maintainability preferences.
Correction: Discuss tradeoffs first; optimize for readable, maintainable human-owned code rather than theoretical elegance.
