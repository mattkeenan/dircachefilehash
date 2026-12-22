<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: privacy   Phase: retrospective   Task: 38
     Window start: 22fc6f21fe787b987255e16a28620efcdc7e0005   Run key: ee88000bd793-1797953758
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

# Privacy review: retrospective changeset, task 38

I read the whole changeset (`/tmp` changeset file for the retrospective phase, first round). I looked for names of people, hosts, accounts, private services or projects, internal URLs, and output copied from a local tool.

**Result**: no personal name, address, host, account, URL, home path or scratch path appears in the added lines. A pattern search for home paths, scratch paths, e-mail addresses, URLs and IP addresses matched only the generic description of a `file://` source form in `d-implementation-plan.md`, where the change is a ticked box.

**Judged generic**
- Commit ids, counts, timings, the processor type, and the names of public tools and projects.
- The sign-off, which names a model and not a person.
- Descriptions of what the scrub leaves out, in `g-testing-exec.md` and `j-retrospective.md`. They give kinds and counts only, which the owner has ruled acceptable.
- `CHANGELOG.md`, `h-rollout.md` and `i-maintenance.md` say that some published copies cannot be changed by a push. They do not say which, as decision 5 in `b-requirements-plan.md` allows.

**Limits**: I did not open the term list, the scrub directory or its reports. I therefore cannot say whether a word that looks ordinary is one of the owner's listed terms. The privacy step covers that.

## Findings

1. **Two documents point the reader to the saved reports that say more than decision 5 allows the documents to say**

   `implementation-guide/38-feature-scrub-private-text-from-the-history/j-retrospective.md` line 59, and the "TC-15, decision 5" paragraph of `g-testing-exec.md` (line 54).

   Kind of knowledge: a signpost to details about the owner's remaining public exposure. No private text is on either line. Each line says how many saved reports go further than the plans, and which phase and round they belong to. That narrows a large set of reports to a few. Decision 5 has the later documents say that such copies exist, but not which.

   The changeset records that the owner chose to leave the reports as they are. It does not record a ruling on whether these documents should say where to find them.

   Owner's choice:
   - keep the lines as open disclosure; or
   - keep the disclosure and drop the location, for example: "The owner decided that saved reports stay unedited, as decision 5 says."

   Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: no private text found; the retrospective and testing record tell readers which saved reports say more about published copies than the plans may, so the owner should decide whether to keep that pointer
```