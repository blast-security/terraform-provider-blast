## What and why

<!-- One or two sentences. For a sync PR: which API objects changed. -->

## Types added or changed

| Type | Kind (resource / data source) | Policy status | New or changed |
|---|---|---|---|
| | | | |

## Needs a product decision

<!-- API objects not in terraform-sync-policy.json; any new or changed resource attribute (it also needs the
needs-product-signoff label and stays a draft); anything you think the policy gets wrong. "None" if none. -->

## Checklist (AGENTS.md sections 10 and 11; item numbers are section 11)

- [ ] Every resource in this PR is `approved` in `terraform-sync-policy.json` (no resource for Blast-computed objects)
- [ ] No `*_gen.go`, generator header, `rawJSON` or `TODO` left
- [ ] API rewrites (case, prefixes, name vs key, enum labels) keep the configured value; no "inconsistent result"
- [ ] Optional collections and all-optional objects have validators
- [ ] `project_id` uses `projectIDAttribute()` + `planProjectReplace`; tenant-scoped calls use `NoProject`
- [ ] Full-replace `PUT`: fields Terraform doesn't manage can't be silently deleted
- [ ] Page size within the API maximum
- [ ] Mock behaves like the API (rewrites, timestamps, stable order, errors)
- [ ] e2e: create, clean plan, update, import (`<id>` and `<project_id>/<id>`) -> clean plan, empty values, destroy
- [ ] Registry doc, example, CHANGELOG, README table
- [ ] Only one kind in this PR: data sources, resources, or tooling (item 17)
- [ ] Every new or changed resource attribute is listed under "Needs a product decision"; the PR has `needs-product-signoff` and is a draft (item 15)
- [ ] A setting that exists only in Terraform makes no API call when it is the only change (item 13)
- [ ] Safety opt-outs are scoped to what they name or to one apply, or documented "remove after use" (item 14)
- [ ] CHANGELOG: changes to an unreleased resource are in its feature entry, not "Bug fixes" (item 16)
- [ ] No `| grep -q` in scripts; `scripts/e2e_mock.sh` passed three times in a row (item 12)
- [ ] Every safety claim in this PR or its docs has an e2e step that tries to break it (item 18)
- [ ] No secrets, state, tenant IDs or internal details (public repo)

## Docs PR

<!-- Changes to docs/, CHANGELOG.md or modules/ get a blast-docs PR automatically after merge. Link it here if one is
already open, or write "automatic after merge" or "none". -->

## Test output

```
go vet ./...
go test ./...
scripts/e2e_mock.sh terraform
```

## Unsure about

<!-- Anything a reviewer should look at closely. -->
