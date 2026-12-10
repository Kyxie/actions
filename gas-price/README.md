# Gas Price

Gas Price is a one-shot job that checks Canadian gas price predictions and can send an email report through Resend.

## Image builds

From the `gas-price` directory in a clean checkout on a branch, run `just release` to publish a patch release. The first patch release is `v0.0.1`. Use `just minor` or `just major` for the other version bumps. The release command pushes the branch and the `vX.Y.Z` tag together.

The `gasprice-builder` GitHub Actions workflow publishes `ghcr.io/kyxie/gas-price` when the release tag is pushed. Each release publishes the version tag and `latest` for Linux amd64 and arm64. The Swarm stack uses the version tag so Renovate can track releases.

Make the GHCR package public to let Swarm pull it anonymously. For a private package, authenticate with a GitHub token that has `read:packages` and configure your scheduler to pass the registry credentials to Swarm.

## Runtime configuration

Copy `.env.example` to `.env` in this directory for local Docker runs.

| Variable | Value |
| --- | --- |
| `SENDER_EMAIL` | Sender address on a domain verified with Resend. Previously the Actions variable `USERNAME`. |
| `SENDER_PASS` | Resend API key. Previously the Actions secret `PASSWORD`. |
| `USERS` | Single-line JSON array of recipients. Each object has `name`, `city`, and `email` fields. Set `subscribe` to `false` to skip a recipient. |
| `ENABLE_EMAIL` | Set to `false` to fetch and print the report without sending email. Change it to `true` to send. |

Use the city names listed on [Gas Wizard](https://gaswizard.ca/gas-price-predictions/). In Docker env files, write the JSON for `USERS` directly after `USERS=` without surrounding the array in shell quotes.

## Run in Swarm

Deploy `stacks/gas-price/stack.yml` from the Swarm repository through Portainer. The stack schedules a daily run at 10:08 in `America/Toronto`. It sets `SENDER_EMAIL`, `USERS`, and `ENABLE_EMAIL` in the stack and loads the Resend key from the `gas_price_smtp_pass` secret.

## GitHub Actions tracker

In `.github/workflows/gasprice-tracker.yml`, the `run-gas-price-script` job's `if` condition defaults to `${{ false }}`. GitHub skips the job on scheduled and manual runs. Change it to `${{ true }}` to resume tracking on GitHub. If the workflow was previously disabled in the GitHub UI or API, re-enable it once after the YAML change reaches the default branch so GitHub can evaluate the condition.

## Run locally

From the `gas-price` directory, build the image and run it with the configured env file.

```sh
just build
just run
```

Keep `ENABLE_EMAIL=false` for a dry run.
