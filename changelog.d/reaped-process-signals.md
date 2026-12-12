### Fixed

- Never signal a process when closing an agent that ended earlier: the kernel may have given its old process ID to an unrelated program, such as a terminal session, which was then killed. (#37 by @oneo-me)
- Keep a recorded agent's group for the next start, instead of ending it, when its processes cannot be looked up. (#37 by @oneo-me)
