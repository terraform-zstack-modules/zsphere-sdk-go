# ZSVirt management API compatibility

**Unreleased changes against v1.1.4 (77cdf0c).** The reference management source is f47403fa. Selected operations passed lab checks on ZSVirt 1.2.0.60. A published module still requires independent verification.

## Removed deletion methods

**Breaking change for callers of the following 16 methods.** ZSVirt excludes these operations from its product scope. The SDK removes the methods and their dedicated `Param`, `ParamDetail` and `EventView` types. Remove references before upgrading. There is no equivalent ZSVirt operation. Do not substitute a parent resource delete.

| Area | Removed ZSClient methods |
|---|---|
| CDP | `DeleteCdpPolicy`, `DeleteCdpTask` |
| Flow monitoring | `DeleteFlowCollector`, `DeleteFlowMeter` |
| Multicast | `DeleteMulticastRouter` |
| VPC firewall | `DeleteFirewall`, `DeleteFirewallRule`, `DeleteFirewallRuleSet`, `DeleteFirewallIpSetTemplate`, `DeleteFirewallRuleTemplate` |
| Policy routing | `DeletePolicyRouteRule`, `DeletePolicyRouteRuleSet`, `DeletePolicyRouteTable`, `DeletePolicyRouteTableRouteEntry` |
| SLB | `DeleteSlbGroup` |
| VMware | `DeleteVCenter` |

`DeleteVxlanL2Network` remains available at `DELETE /v1/l2-networks/vxlan/{uuid}`. Verify the target is the intended VXLAN network before deleting it. The server declares this route on `APIDeleteVxlanL2Network` with `@NoSDK` and `@NoDoc`. Preserve the client method when updating generated sources. [Scope tests](../../../pkg/client/delete_scope_test.go) check the exclusions and the VXLAN request.

## Action migration and regeneration checks

A missing scope now stops the request locally. Use the typed methods in [delete targets](../../../pkg/client/delete_targets.go) and [action results](../../../pkg/client/action_results.go). Check errors before relying on a previous call pattern.

| Intent | Required input and effect |
|---|---|
| Delete NIC QoS | Call `DeleteNicQosWithTargets(ctx, nicID, "in", mode)` or use `"out"`. The route uses a NIC UUID even though it starts with vm-instances. Check both directions afterwards. |
| Remove an address | Supply the VM, L3 and IP to `DeleteVmStaticIpWithTargets`. Supply the L3 and explicit used IP IDs to `DeleteIpAddressWithTargets`. |
| Detach a tag, host or network service | Use `DetachTagFromResourcesWithTargets` with a nonempty resource list, `DetachDataVolumeFromHostWithTargets` with both IDs, or `DetachNetworkServiceFromL3NetworkWithTargets` with the L3 and service name. |
| Delete a VM setting or QoS | Single-ID methods for HA level, SSH key, XML hook, console password, XML, boot mode, volume QoS and VIP QoS address subresources. Check platform defaults for port and QoS scope. |
| Read or write multiple results | Prefer the corresponding `List` method, including for writes. Legacy single-result wrappers return ErrNotFound for zero rows or ErrDuplicateId for multiple rows. The write may already have completed. Reconcile before retrying. |
| Read with required filters | Use the indicated `WithParams` or `List` method with the generated ParamDetail. For example, `GetResourceNamesList` sends each UUID as a separate query value. |
| Submit a backup, volume template or CDP operation | Use the corresponding `Submit` method with its volume or task ID. The old Async signature lacks that ID and returns an error before submission. |

Global billing cleanup and the unconfirmed multicast rendezvous and flow-meter network removal methods reject the old single-ID form. Plugin availability and route semantics require verification on each release target.

After generating or importing actions, run `go test -count=1 ./pkg/client ./pkg/unit_test`. [Deletion tests](../../../pkg/client/delete_targets_test.go) pin method, path, and selectors. [Action tests](../../../pkg/client/action_contract_test.go) check duplicate resource deletion routes, missing IDs, response cardinality and async requests. Verify new routes against platform contracts and add independent mock cases before site tests. A passing test cannot prove an uninstalled plugin is compatible.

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

## Primary storage migration

Use `GetPrimaryStorageCandidatesForVmMigrationListWithParams` with
`param.GetPrimaryStorageCandidatesForVmMigrationParamDetail`. A nil pointer
omits the corresponding filter (`WithDataVolumes` or `MigrateStorageOnly`).
The existing list and single-result calls keep their default behavior.

For a root-only Ceph move, explicitly set `WithDataVolumes` to false in both
the query and action. Set `WithSnapshots` to false and supply the destination
primary storage UUID in the action. Put `ceph::rootPoolName::<pool>` in
`BaseParam.SystemTags` at the request root. Both `PrimaryStorageMigrateVm` and
`SubmitPrimaryStorageMigrateVm` preserve the tag. Follow the submission receipt
to completion and verify the root volume's install path. A same-pool request
can succeed without moving the disk. Cross-pool validation requires a second
eligible root pool. See the [request tests](../../../pkg/client/storage_migration_test.go).

## CPU and memory capacity

The deprecated `GetCpuMemoryCapacity(ctx)` now returns a local error without making a request. Migrate to an authorized scope, for example:

```go
capacity, err := cli.GetCpuMemoryCapacityWithParams(ctx, param.GetCpuMemoryCapacityParamDetail{
    ClusterUuids: ids,
})
```

Choose exactly one of `ZoneUuids`, `ClusterUuids`, `HostUuids`, or explicit `All: true` (zone breakdown). Use unique IDs. A named scope accepts an optional `HypervisorType` pointer to KVM or ESX. The server clears this filter for All, so the client rejects that combination.

Match rows by resource UUID. Missing requested resources (including those without eligible hosts), missing counters and inconsistent totals return `ErrUnconfirmed`. Preserve explicit zeros. Never widen the query on error. These counters cannot guarantee placement. See [request and response tests](../../../pkg/client/cpu_memory_capacity_test.go).

## VM metadata and recycling

On the reference platform, updating an existing VM userdata tag can fail with `SYS.1007`. Preserve the existing tag and surface the error. Deleting and recreating the tag can lose the original data. A VM deletion policy controls recycling after destruction. It provides neither per-instance deletion protection nor an exact expunge time. See [policy and tag tests](../../../pkg/client/vm_policy_contract_test.go).

## Site compatibility

- Keep the default local signing behavior or use `WithAccessKeyTimeZone(time.UTC)` for GMT. For a server comparing wall time without applying offsets, load the verified management zone using `time.LoadLocation`, check its error, then call `WithManagementTimeZone(loc)`. This takes precedence over the existing setting and emits RFC1123Z. Pass nil to restore the previous behavior. Check clock synchronization on `ErrClockSkew`. Never retry a write just to test another time zone.
- For a VIP that returns a management node URL, configure exact receipt origins via `WithJobReceiptOrigins("http://mn.example.invalid:8080")` and use `WithJobUUID` for each write. Only the expected API job path and preallocated UUID qualify. Poll the returned location through the configured client. Never send credentials to the raw event location. Leave the list empty for same-origin validation.
- `JobResult.Decode` and `DecodeInventory` support RFC3339 and legacy creation, update, attach and detach dates using the existing SDK date parser (UTC+8 for legacy values). Invalid dates still require reconciliation. For a standalone NIC, verify the actual inventory UUID, L3 and attachment before use. The server can assign a different ID.

## Progress, storage and metadata changes

| Area | Migration and recovery |
|---|---|
| Task progress | Use `ListTaskProgress` for the aggregate and all substeps. `GetTaskProgress` returns the first entry or `ErrNotFound` on an empty list. Only `QueryJob` establishes job state. |
| Volume growth | Both synchronous and Submit variants require a volume UUID and positive target size in bytes. An optional root VM UUID must be valid. Compare the current size before submitting and read back the volume on completion. |
| Hostname | Older clients could send a hostname DELETE to the VM itself. Use a corrected client for GET and DELETE on `/vm-instances/{uuid}/hostnames`. `SubmitSetVmHostname` and `SubmitDeleteVmHostname` return receipts. Check the VM remains accessible after removal. |
| System tags | Use `CreateSystemTagWithParams` or `SubmitCreateSystemTag`. The legacy zero-argument method now fails locally. Use `CreateSystemTagsBatch` or `SubmitCreateSystemTags` for multiple tags. The legacy singular return method rejects multiple inputs before sending. A count mismatch after a batch write requires reconciliation. Update and delete with `SubmitUpdateSystemTag` and `SubmitDeleteTag` using a tag UUID. |
| User data | Pass raw bytes once to `VMUserDataTag`. Append the result to the VM creation request's SystemTags. Duplicate or invalid user data is rejected. VM update now preserves outer tags. For existing tags use their dedicated operations. Encoding is reversible. Keep the data out of diagnostics. |
| Security groups | Native deletion may remove a group with attached NICs. Prefer `SubmitDeleteUnusedSecurityGroup` with visibility of all members and external rules. `ErrSecurityGroupInUse` means the delete was withheld. Serialize other writers because the two checks and deletion are separate requests. Existing direct methods still request native deletion. |
| Global license | `GetLicenseInfo` maps a missing global endpoint (HTTP 404) to `pkg/errors.ErrNotSupported`. No expiry date or platform ID is synthesized. |
| VM recovery | Keep the ordered disk UUIDs and policies before destruction. On the tested platform recovery restored the root disk only. Verify ownership, availability and original order before explicitly reattaching retained data disks. |

[Metadata tests](../../../pkg/client/resource_metadata_test.go) · [Reference guard](../../../pkg/client/security_group_guard_test.go) · [Public consumer contract](../../../pkg/client/resource_lifecycle_contract_test.go)

## Existing NIC and VM writes

Use [the receipt tests](../../../pkg/client/vm_resource_submission_test.go) to check the five methods below. These methods submit one operation each. Preserve the original job ID for recovery.

| Method | Contract and verification |
|---|---|
| SubmitAttachVmNicToVm | Supply both UUIDs. The native POST path uses `nices`. Check the existing NIC now belongs to the intended VM. |
| SubmitDetachVmNic | Requests retention via DELETE query parameter `systemTags=releaseVmNicAfterDetachVmNic::false`. Verify the same UUID, IP, MAC and L3, with no VM association. |
| SubmitDeleteVmNic | Explicit deletion of an owned NIC with a valid deletion mode. Verify absence and preservation of the primary NIC. |
| SubmitChangeInstanceOffering | Verify the offering UUID and resulting CPU and memory. |
| SubmitChangeVmPassword | Requires a running guest with an available QGA channel. Never store the password with the job. An accepted job can still fail with VM.1011. |

**Retention limits.** First verify tag support on an expendable secondary NIC. A server ignoring the tag may release the NIC. The existing DetachL3NetworkFromVm and SubmitDetachL3NetworkFromVm methods retain their original server-default behavior. Never fall back to those methods after a failed retention request.

Detachment on the tested platform removed security group references. Record the ordered memberships with QueryVmNicInSecurityGroup before detaching. Reattach in isolation, reconcile the authorized set with SubmitSetVmNicSecurityGroup and verify membership and priorities before exposing the guest. A single detach or attach cannot provide atomic policy continuity.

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
