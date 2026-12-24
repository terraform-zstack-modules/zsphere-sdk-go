# ZSVirt management API compatibility

**Unreleased changes against v1.1.3 (beea875).** The reference management source is f47403fa. Selected operations passed lab checks on ZSVirt 1.2.0.60. A published module still requires independent verification.

## Migration

| Operation | Caller action | Local test |
|---|---|---|
| Remove a NIC or rule | Supply both group and NIC to `SubmitRemoveVmNicFromSecurityGroup`. Delete rules by rule UUID. An empty ID fails locally. Detaching a disk or ISO uses the relationship route. | [Missing IDs and failure routes](../../../pkg/client/relationship_routes_test.go) |
| IP capacity | Replace the no-argument `GetIpAddressCapacity`, which now returns a local error, with `GetIPCapacity(ctx, param.IPCapacityScope{L3NetworkUUIDs: ids})`. Choose one of L3, IP range, zone, or explicit All. Authorize each target and check IPAM first. Match by ResourceUUID, check count pointers for presence and treat missing rows as unconfirmed. | [Scope, repeated keys and missing data](../../../pkg/client/network_contracts_test.go) |
| NIC groups | Prefer add/remove for incremental changes. `SetVmNicSecurityGroups` replaces the desired set. Use unique contiguous priorities from 1. Nil refs fail. An explicit empty slice requests clearing. Re-read membership after changes. The legacy singular method may return an error **after a write** if the returned count differs from one. Never resubmit on that basis. | [Arrays, priorities and clear](../../../pkg/client/network_contracts_test.go) |
| Management requests | Configure `WithAPITransport("https", transport)` for verified TLS, including the site's CA pool. The legacy default remains HTTP. Redirects are rejected. Foreign receipt metadata requires explicit configuration. Polling signs each GET with its own date, including the default timezone. Do not rely on raw request diagnostics or automatic GET retries. | [TLS, signing, concurrent UUIDs and cancellation](../../../pkg/client/signed_job_requests_test.go) |
| VM creation | Use DiskAOs for multiple disks. Include exactly one boot disk in a nonempty list. A data disk uses one positive size, template, offering or typed source. Do not combine the list with legacy data disk offerings. DataDiskSizes is rejected. | [Disk and lifecycle cases](../../../pkg/client/job_receipt_test.go) |
| Snapshots and images | For individual deletion use `SubmitDeleteSingleVolumeSnapshot`. The generic delete can default to chain scope. Validate image UUID and storage failures. Synchronous snapshot template creation can return both the created image and `*PartialImageError`. Reconcile replicas before another operation. | [Single deletion and partial results](../../../pkg/client/job_receipt_test.go) |
| Guest tools | GetVmQga and GetImageQga read configuration. GetVmGuestToolsInfo reads status, version and features. Supply a **VM UUID** to GetGuestToolsState. No match, multiple matches or the wrong VM are errors. No execution or transfer capability is inferred. | [Read-only routes](../../../pkg/client/guest_tools_queries_test.go) |

## Site compatibility

- Keep the default local signing behavior or use `WithAccessKeyTimeZone(time.UTC)` for GMT. For a server comparing wall time without applying offsets, load the verified management zone using `time.LoadLocation`, check its error, then call `WithManagementTimeZone(loc)`. This takes precedence over the existing setting and emits RFC1123Z. Pass nil to restore the previous behavior. Check clock synchronization on `ErrClockSkew`. Never retry a write just to test another time zone.
- For a VIP that returns a management node URL, configure exact receipt origins via `WithJobReceiptOrigins("http://mn.example.invalid:8080")` and use `WithJobUUID` for each write. Only the expected API job path and preallocated UUID qualify. Poll the returned location through the configured client. Never send credentials to the raw event location. Leave the list empty for same-origin validation.
- `JobResult.Decode` and `DecodeInventory` support RFC3339 and legacy creation, update, attach and detach dates using the existing SDK date parser (UTC+8 for legacy values). Invalid dates still require reconciliation. For a standalone NIC, verify the actual inventory UUID, L3 and attachment before use. The server can assign a different ID.

## Recoverable writes

The following new Submit methods return a location, native response and error. They do not wait for completion.

| Method | Verify after completion |
|---|---|
| SubmitCreateVmNic | NIC, L3 and IP |
| SubmitSetVmNicSecurityGroup | All returned associations and effective priorities |
| SubmitChangeSecurityGroupRuleState | Selected rules only |
| SubmitChangeVmImage | VM, requested root image and retained data volumes |
| SubmitCreateDataVolumeFromVolumeTemplate | Volume, template and storage |
| SubmitCreateDataVolumeFromVolumeSnapshot | New volume and original snapshot |
| SubmitCreateRootVolumeTemplateFromRootVolume | Image and original root volume |
| SubmitCreateRootVolumeTemplateFromVolumeSnapshot | Image and per-storage failures |

1. Persist the site, principal, operation and a fresh 32-hex UUID before submitting. Use `client.WithJobUUID(ctx, id)` on that write only. Reusing an ID does not make a write idempotent.
2. For immediate completion inspect the response. For HTTP 202 retain the validated location. Body and header IDs must agree with each other and the supplied ID. Inspect `*client.ReceiptError` for conflicting identifiers. Never follow a conflicting URL or replay an uncertain write.
3. After confirming ownership again, use `QueryJob(ctx, id)` with the original principal for one GET. Inspect both state and error. Processing may return an empty object. A successful job still requires the operation-specific event and resource readback. `result.Decode("inventory", &out)` rejects a missing or empty object. For void actions verify the resource relationship directly. For template creation inspect the entire event including failures.

A 503 carrying a recognized native error code such as `SYS.1001` reports JobFailed. A 404 reports JobExpired. Bare proxy failures, malformed replies or interrupted calls require reconciliation. Expired and unknown results never authorize automatic replay. `Wait` remains available for bounded polling. Set a context deadline.

## Verification and release handoff

- Local checks used Go 1.24.3 with GOWORK disabled. See [test commands](../../../README.md#testing). The [external consumer tests](../../../pkg/client/sdk_contract_test.go) exercise eight submissions and twelve read routes. A temporary local module archive passed these tests in a separate module without replace directives. This archive carries no release identity.
- For each release candidate, repeat against the actual published tag in a clean consumer. Record resolved module path, tag, commit, module sum, toolchain, management build and enabled plugins. Verify the binary dependency list. Repeat tests after changing either side.
- On an authorized isolated site, compare two networks with distinct capacities, disabled IPAM and a denied identity. Test NIC group addition and removal with an existing member and protected group. Verify other members, parent resources and rules survive.
- Exercise multi-disk creation, lifecycle, disk and ISO detach, snapshot rollback and individual deletion on a disposable chain. Check surviving snapshots and storage copies. Verify stopped-VM and storage prerequisites before image replacement.
- Interrupt a submission after acceptance. Recover with a new client and the original principal, verify exactly one side effect, then compare guest status for online and offline VMs. Record sanitized evidence and resource restoration.
- Until verified, do not promote a build solely on mock results. For rollback, stop new writes and reconcile in-flight IDs. Resume only on a compatible verified version. Never switch back to an unsafe deletion route.
