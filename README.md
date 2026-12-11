# hetzner-krm-extensions

Kubernetes kinds for the Hetzner Cloud resources that Terraform's
`hetznercloud/hcloud` provider manages: servers and their snapshots, volumes,
networks with their subnets and routes, firewalls, load balancers with their
services and targets, floating and primary IPs and their reverse DNS,
certificates, SSH keys, placement groups, and DNS zones and records. Hetzner
publishes no Kubernetes operator for these; its own cloud controller manager
and CSI driver serve a cluster's nodes, load balancers and volumes.

By the numbers: `hetznercloud/hcloud` has 30 resources. This repository adds
**28 kinds** standing in for **26 of 30** of them. The other 4 are in "Not
covered" below.

**Readiness:** every kind is `fake`: proven against the fake API built from
`types.yaml` (`TestEveryKindOnFake`, and the rehearsal cassettes in
`hack/fake/cassettes`), not yet against the real API. There is no live test
account yet, so `hack/live/live.yaml` lists no kinds.

## How it works

Hetzner serves its Cloud API's OpenAPI spec from its documentation host
(`https://docs.hetzner.cloud/cloud.spec.json`). `hack/gen/vendor.yaml` pins
the file's sha256, and `hack/gen/fetch-specs.sh` downloads it and refuses any
other. [krm-rest-runtime](https://github.com/highfivelabs/krm-rest-runtime)'s
generator reads it with `vendor.yaml`, which corrects the matching of
Terraform types to API paths, and with the hand-written kinds in
`hack/gen/kinds/`, and writes:

- `types.yaml`: per kind, its API calls, path parameters and Terraform equivalents
- `config/crds/`: one CRD per kind, its spec the API's request body
- `zz_generated.report.md`: the full list, with the draft kinds' open items

One generic manager (`cmd/manager`) runs every kind on krm-rest-runtime's
reconciler: it creates the resource, reads it back every 10 minutes and puts
back anything changed outside Kubernetes, and deletes it with the object.
Spec fields keep the API's own names, so Hetzner's API reference applies
field for field. Path parameters are spec fields too. Requests keep to the
rate limit of a project (3,600 an hour): 0.9 a second, unless the manager's
`--api-qps` names another.

**Hetzner specifics.**

- Many changes are actions, not updates. The manager makes the call and waits
  for the action to finish: a server's type (powering a running server off
  and on again, and never growing its disk), a volume's size, a load
  balancer's type and algorithm, a network's IP range, a firewall's rules, a
  zone's TTL and primary nameservers, and an RRSet's records and TTL.
- Fields with no such call here are set at create only; a changed spec shows
  as drift. Delete and rebuild protection, backups, rescue mode, ISOs and
  power state are not managed.
- Attachments are their own kinds: `VolumeAttachment`, `ServerNetwork`,
  `LoadBalancerNetwork`, `FloatingIpAssignment`, the three load balancer
  targets and the two firewall attachments. A changed one is detached and
  attached again.
- Reverse DNS is covered for floating and primary IPs, not for a server's or
  a load balancer's own address.
- `ZoneRrset` owns a whole record set; `ZoneRecord` adds one record and leaves
  the others. Use one of the two for a given set.
- Hetzner answers a server's create with a root password when no SSH key is
  given. The manager does not keep it, so set `ssh_keys`.

## Install

```sh
kubectl kustomize config/default | KO_DOCKER_REPO=<registry> ko resolve -f - | kubectl apply --server-side -f -
```

Then, in each namespace that manages Hetzner resources, a Secret with `token`
(a project's API token, Read & Write) and a Connection named `default`
(`config/samples/connection.yaml`). Secret values (an uploaded certificate's
`private_key`) go in a Kubernetes Secret, not the spec:
`spec.secretRefs: {<field>: {name, key}}` fills that body field.

To run only some API groups, install those groups' CRDs from `config/crds`
and pass `--groups` to the manager.

## Kinds

| Kind (`v1alpha1`) | Terraform equivalent | Shape | Read, or the call that makes the link |
| --- | --- | --- | --- |
| `certificate.hetzner.hfl.dev` `Certificate` | `hcloud_certificate`, `hcloud_managed_certificate`, `hcloud_uploaded_certificate` | crud | `GET /certificates/{id}` |
| `firewall.hetzner.hfl.dev` `Firewall` | `hcloud_firewall` | crud | `GET /firewalls/{id}` |
| `firewall.hetzner.hfl.dev` `FirewallLabelAttachment` | `hcloud_firewall_attachment` | assoc | `POST /firewalls/{firewall_id}/actions/apply_to_resources` |
| `firewall.hetzner.hfl.dev` `FirewallServerAttachment` | `hcloud_firewall_attachment` | assoc | `POST /firewalls/{firewall_id}/actions/apply_to_resources` |
| `floating.hetzner.hfl.dev` `FloatingIp` | `hcloud_floating_ip` | crud | `GET /floating_ips/{id}` |
| `floating.hetzner.hfl.dev` `FloatingIpAssignment` | `hcloud_floating_ip_assignment` | assoc | `POST /floating_ips/{floating_ip_id}/actions/assign` |
| `floating.hetzner.hfl.dev` `FloatingIpRdns` | `hcloud_rdns` | assoc | `POST /floating_ips/{floating_ip_id}/actions/change_dns_ptr` |
| `load.hetzner.hfl.dev` `LoadBalancer` | `hcloud_load_balancer` | crud | `GET /load_balancers/{id}` |
| `load.hetzner.hfl.dev` `LoadBalancerIpTarget` | `hcloud_load_balancer_target` | assoc | `POST /load_balancers/{load_balancer_id}/actions/add_target` |
| `load.hetzner.hfl.dev` `LoadBalancerLabelTarget` | `hcloud_load_balancer_target` | assoc | `POST /load_balancers/{load_balancer_id}/actions/add_target` |
| `load.hetzner.hfl.dev` `LoadBalancerNetwork` | `hcloud_load_balancer_network` | assoc | `POST /load_balancers/{load_balancer_id}/actions/attach_to_network` |
| `load.hetzner.hfl.dev` `LoadBalancerServerTarget` | `hcloud_load_balancer_target` | assoc | `POST /load_balancers/{load_balancer_id}/actions/add_target` |
| `load.hetzner.hfl.dev` `LoadBalancerService` | `hcloud_load_balancer_service` | assoc | `POST /load_balancers/{load_balancer_id}/actions/add_service` |
| `network.hetzner.hfl.dev` `Network` | `hcloud_network` | crud | `GET /networks/{id}` |
| `network.hetzner.hfl.dev` `NetworkRoute` | `hcloud_network_route` | assoc | `POST /networks/{network_id}/actions/add_route` |
| `network.hetzner.hfl.dev` `NetworkSubnet` | `hcloud_network_subnet` | assoc | `POST /networks/{network_id}/actions/add_subnet` |
| `placement.hetzner.hfl.dev` `PlacementGroup` | `hcloud_placement_group` | crud | `GET /placement_groups/{id}` |
| `primary.hetzner.hfl.dev` `PrimaryIp` | `hcloud_primary_ip` | crud | `GET /primary_ips/{id}` |
| `primary.hetzner.hfl.dev` `PrimaryIpRdns` | `hcloud_rdns` | assoc | `POST /primary_ips/{primary_ip_id}/actions/change_dns_ptr` |
| `server.hetzner.hfl.dev` `Server` | `hcloud_server` | crud | `GET /servers/{id}` |
| `server.hetzner.hfl.dev` `ServerNetwork` | `hcloud_server_network` | assoc | `POST /servers/{server_id}/actions/attach_to_network` |
| `server.hetzner.hfl.dev` `Snapshot` | `hcloud_snapshot` | crud | `GET /images/{id}` |
| `ssh.hetzner.hfl.dev` `SshKey` | `hcloud_ssh_key` | crud | `GET /ssh_keys/{id}` |
| `volume.hetzner.hfl.dev` `Volume` | `hcloud_volume` | crud | `GET /volumes/{id}` |
| `volume.hetzner.hfl.dev` `VolumeAttachment` | `hcloud_volume_attachment` | assoc | `POST /volumes/{volume_id}/actions/attach` |
| `zone.hetzner.hfl.dev` `Zone` | `hcloud_zone` | crud | `GET /zones/{id_or_name}` |
| `zone.hetzner.hfl.dev` `ZoneRecord` | `hcloud_zone_record` | assoc | `POST /zones/{zone}/rrsets/{name}/{type}/actions/add_records` |
| `zone.hetzner.hfl.dev` `ZoneRrset` | `hcloud_zone_rrset` | upsert | `GET /zones/{id_or_name}/rrsets/{rr_name}/{rr_type}` |

## Not covered

<!-- BEGIN generated: not covered (krmgen.py, from vendor.yaml hardBlocks and draftNotes) -->
4 of the 30 Terraform gap types have no kind: 4 are drafts (generated, never reconciled; each open item in `zz_generated.report.md`).

| Terraform | Status | Why |
| --- | --- | --- |
| `hcloud_inference_token` | draft `InferenceToken` | api.hetzner.com, as hcloud_storage_box. |
| `hcloud_storage_box` | draft `StorageBox` | Storage boxes are on api.hetzner.com, another host than the Cloud API's; not built yet. |
| `hcloud_storage_box_snapshot` | draft `StorageBoxSnapshot` | api.hetzner.com, as hcloud_storage_box. |
| `hcloud_storage_box_subaccount` | draft `StorageBoxSubaccount` | api.hetzner.com, as hcloud_storage_box. |
<!-- END generated: not covered -->

## For agents (MCP)

`cmd/mcp` serves this repository's kinds over the Model Context Protocol
(stdio), from `types.yaml`, `config/crds` and the live tests' records.
`.mcp.json` registers it, so an agent session opened in this repository has
it without setup. Elsewhere, run it from the repository root:

```sh
go run ./cmd/mcp
```

Its tools: `list_kinds`, `find_kinds_for_terraform`, `describe_kind` (every
field, the REST calls, the live record), `example` (the live-tested spec
where there is one), `validate_manifest` (the CRD schema, as the API server
checks it) and `plan_on_fake` (the controller run against the fake API, with
every REST call it makes). Nothing it does reaches the real API.
krm-rest-runtime's README ("For agents") has the details.

## Regenerate

```sh
hack/gen/generate.sh             # needs python3 + pyyaml, and krm-rest-runtime beside this repo
go test ./...
```

When Hetzner changes the spec, `generate.sh` stops and prints the new
sha256: review the change, set it in `hack/gen/vendor.yaml`, delete
`hack/gen/specs/` and run `generate.sh` again. To move to a new provider
release, change `tf_version` (and the gap list) in
`hack/gen/terraform-gaps.json`, run krm-rest-runtime's
`gen/tfschema.py hack/gen/vendor.yaml` (needs terraform), then
`hack/gen/generate.sh`, and commit what changes.
