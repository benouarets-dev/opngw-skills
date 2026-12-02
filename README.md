# Agent skills for opngw

Skills that teach coding agents (Claude Code, Codex, Cursor, Gemini CLI and others) to build
applications behind opngw and to run it. They follow the open [agent skills](https://agentskills.io)
format.

## Install

```sh
npx skills add benouarets-dev/opngw-skills          # choose skills and agents
pnpm dlx skills add benouarets-dev/opngw-skills
npx skills add benouarets-dev/opngw-skills --skill '*' -y  # all skills, without questions
npx skills add ./opngw-skills                       # from a local checkout
```

Without Node.js:

```sh
uvx --from "git+https://github.com/benouarets-dev/opngw-skills" opngw-skills add
uvx --from ./opngw-skills opngw-skills add          # from a local checkout
```

`opngw-skills add` writes to `.agents/skills` and `.claude/skills` of the current project; `--global`
installs for the user, `--agent` limits the agents, `list`, `update` and `remove` do what they say.

## Update

```sh
npx skills update
pnpm dlx skills update
uvx --refresh --from "git+https://github.com/benouarets-dev/opngw-skills" opngw-skills update
```

## Skills

| Skill | For |
|---|---|
| [opngw](opngw/SKILL.md) | Entry point: model, rules, which skill for what |
| [opngw-app](opngw-app/SKILL.md) | Build an application and host it on opngw (`opngw.yaml` manifest, buckets, databases); starters, local gateway |
| [opngw-install](opngw-install/SKILL.md) | Command line tool, images, single-host installer, Compose, cluster and nodes, standalone gateway |
| [opngw-config](opngw-config/SKILL.md) | `opngw.yaml`: every field, dry run, deploy, pipeline |
| [opngw-auth](opngw-auth/SKILL.md) | API keys, OAuth/OIDC, scopes |
| [opngw-identity](opngw-identity/SKILL.md) | Verify the signed identity header |
| [opngw-protection](opngw-protection/SKILL.md) | Limits, WAF, firewall rules, validation, CORS |
| [opngw-versions](opngw-versions/SKILL.md) | API versions and their retirement |
| [opngw-certificates](opngw-certificates/SKILL.md) | Public certificates, mTLS, internal ACME |
| [opngw-operations](opngw-operations/SKILL.md) | Error codes, logs, metrics, audit, backups and restore, moving a tenant, data protection |
| [opngw-api](opngw-api/SKILL.md) | Management API with a generated endpoint list |

## License

The starters (`opngw-app/assets`) and the code blocks in the skills are under the
[MIT license](opngw-app/assets/LICENSE), so applications built from them keep their own license. Everything
else, including the texts, is AGPL-3.0-only like opngw.

## Keeping them current

A change to [opngw](https://github.com/benouarets-dev/opngw) updates the skills at the same time
(a commit here next to the one there). The gates enforce what can be checked, with both
repositories checked out side by side (`opngw/` and `opngw-skills/`):

- `cargo test -p opngw-control --test api skills` in opngw reads this checkout and applies every example to a control plane, loads the
  node configurations, parses the commands, looks up the endpoints, and compares fields, error codes,
  rule fields and scopes with the code;
- `scripts/check.sh` tests the installer and runs every starter against a real gateway.

After changes to the management API regenerate the endpoint list:

```sh
OPNGW_UPDATE_SKILLS=1 cargo test -p opngw-control --test api skills   # in opngw
```

A new skill gets a directory here, a row above, a row in [opngw](opngw/SKILL.md) and a line in
`pyproject.toml`. `metadata.version` and the package version follow opngw's version.

## License

Text under [AGPL-3.0-only](LICENSE); starters and code examples under
[MIT](opngw-app/assets/LICENSE).
