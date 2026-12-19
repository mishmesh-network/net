# Pull request security

MishMesh Network welcomes contributions from anyone. Because our code ends up in images that people flash on their own devices, pull requests from outside the core team go through a few extra steps before they can be merged. This page explains them for contributors and maintainers.

## What happens to a pull request from an outside contributor

1. You open a pull request from your fork, as usual.
2. CI workflows on your fork run only after a maintainer clicks **Approve and run**. They run with a read-only token and no secrets.
3. The **External PR gate** labels the pull request `external` and `approval-needed` and waits.
4. The **PR review** bot posts one comment with a recommendation (`MERGE`, `REQUEST_CHANGES` or `REJECT`). It checks your account history, risky files, the DCO sign-off and the AI disclosure from [AI_POLICY.md](https://github.com/mishmesh-network/net/blob/main/AI_POLICY.md), and asks a free AI model for a second opinion when one is available.
5. A member of the MishMesh Team reads your change and the recommendation. If the change is good, they approve the `external-pr-approval` deployment, which turns the required `external-pr-gate` check green. A new push to the pull request needs a new approval.
6. Then the pull request can be merged.

The bot never approves, merges or closes a pull request. A person always decides.

## How the review bot works

The bot is our own script, `.github/scripts/pr_review.py`, run by `.github/workflows/pr-review.yml`.

- **Rules (always):** account age, how many pull requests the account opened across GitHub in the last 7 days and in how many repositories, requests for testimonials or endorsements, changes to workflows, scripts, build, signing or update code, dependencies, binary or minified files, obfuscated content, missing `Signed-off-by` lines, unticked AI disclosure.
- **Free AI:** OpenRouter, only with models whose ID ends in `:free` and whose listed price is zero, tried one after another (the repository variable `PR_REVIEW_OPENROUTER_MODELS` sets the order). The OpenRouter account has no credits, so nothing can be charged. Never used for private repositories, because free providers may log prompts. (GitHub Models, the first choice in the original design, was retired by GitHub on 30 July 2026.)
- **No AI available:** when no free model answers, the comment says so and keeps the rule-based result. Adding the `ai-review` label runs the review again.

The model never gets tools or credentials. It only reads the diff, and everything written by the pull request author is marked as untrusted data in the prompt.

## Why `pull_request_target` is safe here

Both workflows use `pull_request_target` so that they also run for forks. That trigger has access to repository secrets, so the workflows follow strict rules:

- they never check out, import or run code from the pull request;
- the gate reads `.github/trusted-bots.txt` from the base branch and the author's repository permission through the API;
- the review checks out only its own script, the trusted-bots list and `AI_POLICY.md` from the base branch and reads the pull request through the API;
- tokens get the smallest permissions each job needs.

[zizmor](https://docs.zizmor.sh) checks every workflow change in CI (`.github/workflows/workflow-lint.yml`).

## For maintainers

- People are trusted through write access to the repository, which the MishMesh Team on GitHub grants. No personal account is named in the code. Membership of the team is managed by the organisation owners, and the same team is the reviewer of the `external-pr-approval` environment and the code owner in `CODEOWNERS`.
- `.github/trusted-bots.txt` lists bot accounts only (for example Dependabot).
- "Merge all pull requests" means our own pull requests only. External pull requests always wait for the MishMesh Team's approval of the gate. See [AGENTS.md](https://github.com/mishmesh-network/net/blob/main/AGENTS.md) for the rules AI agents follow in this repository.
- Settings that live outside the repository (rulesets, environments, secrets, Actions policies) are listed in the maintainer checklist in the project workspace.

