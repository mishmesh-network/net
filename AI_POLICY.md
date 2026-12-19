# AI Policy

MishMesh Network is developed with the help of AI coding assistants. We say so openly, and we hold ourselves to clear rules so that every line in this repository has a human who understands it and answers for it.

## Rules for every contribution

1. **A human is responsible.** Whoever opens a pull request must understand every line of it and be able to explain and maintain it. "The AI wrote it" is never an answer in review.
2. **No AI signatures.** Commits, branch names and pull request descriptions carry no AI tool markers: no `Co-Authored-By` lines for tools, no "Generated with/by …" footers, no links to AI sessions, no "written by <tool>" notes and no AI disclosure checkboxes. The person who opens the pull request is its author and answers for it under rule 1.
3. **Human review before merge.** Every pull request needs at least one approving review from a human maintainer who is not the author. Security-relevant and protocol changes need two.
4. **No laundering of other people's code.** Do not use an AI tool to reproduce, translate or "re-implement" code from another project whose licence forbids it or does not allow it to be relicensed under our licence.
5. **Tests and sources.** Generated code must come with tests. Claims in documentation must cite a source or a measurement.

## Reticulum: special rules

The Reticulum Network Stack is distributed under the Reticulum License, which is not an OSI open-source licence and forbids, among other things, using it to create AI training datasets. Its author has also asked that AI tools are not used to produce implementations derived from it. We respect that.

- This repository **does not contain, vendor, fork or re-implement** Reticulum (RNS), LXMF or other code from that project.
- Reticulum is used only as an **unmodified external dependency**, installed from its official distribution, as an **optional** package on the MishMesh Box.
- The `rns/` directory holds **configuration and documentation only**.
- Code in MishMesh that talks to Reticulum (for example configuration generators, bridges) is written and reviewed by humans, uses only Reticulum's public interfaces and documentation, and is clearly marked `area: rns` for extra review.
- Do not paste Reticulum source code into AI tools while working on MishMesh.

## Data and privacy

Never paste router credentials, private keys, personal data or non-public information from users into an AI tool.

## Questions

Ask in [Discussions](https://github.com/mishmesh-network/net/discussions) or write to <dev@mishmesh.network>.
