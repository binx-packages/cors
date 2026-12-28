# Contributing to cors

Thanks for helping! cors is BinX's package for the calls of other sites to a web server.

## Reporting a problem or an idea

Questions and open-ended ideas go to the [discussions board](https://github.com/orgs/binx-lang/discussions), shared by every BinX repository. For a bug or a concrete change, use the issue forms: they ask for what's needed to act on it (the settings, the request with its `Origin`, what you expected, `binx --version`). Search the issues first; it may already be there. A security problem (a site that gets in and shouldn't, a crash or a hang on hostile input) goes to GitHub's private [Report a vulnerability](https://github.com/binx-packages/cors/security/advisories/new) form, never a public issue.

## Pull requests

Every change comes with a test, and `./test.sh` passes: it runs the tests and requires every line of the package to run. `tools/browser.sh` compares with Chrome, when there is one. Format with `binx fmt`, and say what changed in the README.

A change to which origin fits which pattern needs a test with the names that must not fit. Where a rule comes from the Fetch standard, the comment has the address of its section.

For anything bigger than a fix, open an issue first. One pull request per change.

Everything else (how to behave, what makes a good change) is in the [BinX contributing guide](https://github.com/binx-lang/compiler/blob/main/CONTRIBUTING.md).

## License of contributions

This repository is licensed under the [Apache License, Version 2.0](LICENSE). By sending a pull request, you agree that your contribution is licensed the same way (section 5 of the license), including its patent grant. Only send code you wrote yourself, or code whose license allows it.
