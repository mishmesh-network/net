# Documentation hosting

The `Docs site` workflow builds this site and publishes it to GitHub Pages and, when the Cloudflare secrets are set, to the Cloudflare Pages project `mishmesh-docs`.

GitHub Pages does not send `Strict-Transport-Security`, `X-Frame-Options` or `X-Content-Type-Options` for docs.mishmesh.network. Cloudflare Pages sends the headers listed in `docs/_headers`.

## Switch the domain to Cloudflare Pages

1. In this repository, add the Actions secrets `CLOUDFLARE_API_TOKEN` (permission *Account, Cloudflare Pages, Edit*) and `CLOUDFLARE_ACCOUNT_ID`.
2. Run the `Docs site` workflow by hand and open the `pages.dev` address from the log of the `cloudflare` job.
3. In Cloudflare, open the `mishmesh-docs` project, then *Custom domains*, and add `docs.mishmesh.network`. Cloudflare replaces the DNS record that points to GitHub.
4. Check the headers with the [MDN HTTP Observatory](https://developer.mozilla.org/en-US/observatory/analyze?host=docs.mishmesh.network).
5. In the repository settings, remove the custom domain from GitHub Pages. Then delete the GitHub Pages `deploy` job from the workflow.

To go back before step 5, remove the custom domain in Cloudflare and point the `docs` CNAME record to `mishmesh-network.github.io` again. Browsers that have seen the HSTS header require HTTPS for a year, and GitHub Pages provides it.
