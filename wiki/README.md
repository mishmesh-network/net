# wiki/ (source of the GitHub wiki)

This folder is the single source of truth for the [GitHub wiki](https://github.com/mishmesh-network/net/wiki). Do not edit pages in the GitHub wiki web editor: the next sync overwrites them.

## How it works

1. Change or add a page here in a pull request.
2. After it merges to `main`, the [Wiki sync](../.github/workflows/wiki-sync.yml) workflow copies this folder to `net.wiki.git` and pushes it. It uses the built-in `GITHUB_TOKEN` with `contents: write`; no extra secret is needed.
3. Pages deleted here are deleted from the wiki too (`rsync --delete`). This `README.md` is not published.

You can also run the workflow by hand: Actions → Wiki sync → Run workflow.

## Page names and languages

- One page per file. The file name is the page name: `Getting-Started.md` is the page "Getting Started" and is linked as `[[Getting Started]]`.
- English pages have plain names. Polish pages start with `PL-`, for example `PL-Pierwsze-kroki.md`, and are linked with a label: `[[Pierwsze kroki|PL-Pierwsze-kroki]]`. Use ASCII in file names.
- `Home.md` is the start page, `_Sidebar.md` and `_Footer.md` appear on every page. When you add a page, add it to `_Sidebar.md` in both language lists.

## One-time setup

GitHub creates the wiki repository only after the first page is saved in the web UI. If the workflow fails with `repository ... .wiki.git not found`, open the Wiki tab, create any page once and re-run the workflow. This step was done for this repository on 2026-12-13.
