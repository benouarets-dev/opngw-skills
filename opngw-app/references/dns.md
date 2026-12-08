# DNS for application hosts

Deployment DNS binding (opngw ADR-0168 §3).

`environments.<env>.dns: { provider: <DNS provider name of the
tenant>, zone: example.com }` publishes the environment's route hosts (after `hosts`) through that
provider after every successful deployment: `CNAME` to the operator's `[hosting] dns_target`, or
`A`/`AAAA` to `dns_addresses` (the zone apex needs addresses). A host outside the zone or not owned
by the tenant (ADR-0115) is `conflict`, wildcard hosts are `skipped`, previews are never
published. Unchanged hosts write nothing; gone hosts delete only records opngw wrote whose value
is still its own. DNS problems never fail the deployment: its view carries `dns: {state, records:
[{name, type, action, detail}]}` (`synced`, `pending`, `conflict`, `error`); retry with the next
deployment, `opngw deployments dns-sync <id>` or `POST …/deployments/{id}/dns-sync`. Without
`dns` in the manifest, `PATCH …/applications/{id}/environments/{env}` `{"dns": {provider, zone}}`
(`null` removes it) sets it; with it, that is `409 dns_in_manifest`. No `dns_target`/`dns_addresses`
on the installation: `422 dns_target_missing`. Never point the binding at a zone you were not asked
to change.
