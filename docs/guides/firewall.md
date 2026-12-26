# Host Firewall Configuration Guide

Cargoship configures the firewall on every node that runs one. It picks the firewall per node, from the node's operating system and from what is running on it, so a single inventory can target a mix of Enterprise Linux hosts running firewalld, Debian or Ubuntu hosts running ufw, and hosts that manage nftables directly. Firewall management is opt-in: it only runs when `cargoship apply` is given the `--firewall` flag.

Every node cargoship manages gets three things: the private address of every other node in the cluster is trusted, the engine's pod and service CIDR blocks are trusted, and the ports listed in `.host.ports` are opened. Anything beyond that comes from `.config.trust` and from the rules in `.host.firewall.rules`.

## Trusting addresses cargoship cannot discover

The node addresses above are the ones cargoship found on the hosts in the inventory, which is every node a fixed-address fleet has. A cloud or DHCP fleet is the case that breaks: a node's address is not known when the cluster is written down, and a node that scales up after `apply` has run was never in the inventory to discover. `.config.trust.sources` covers that gap by trusting a block rather than an address. Each entry is a CIDR block or an inclusive range, and both forms reach every backend as CIDRs:

```yaml
spec:
  config:
    trust:
      sources:
        - 10.0.0.0/16
        - 10.1.2.2-10.1.2.150
```

An entry is trusted as fully as a node is - all traffic, every port - so keep the blocks as narrow as the fleet allows. `10.0.0.0/8` trusts the whole of that private range, which is rarely what is meant.

## Trusting interfaces

Source trust is not enough for traffic the CNI routes through the host, because firewalld classifies a packet's egress zone by the interface it leaves on, never by address. The case that surfaces this is Cilium with `enable-host-legacy-routing: "true"`: external NodePort or LoadBalancer traffic arrives on the public interface, is DNAT'd to a local pod address, and is handed to the host's forward path on its way to `cilium_host` and a pod's `lxc*` device. Those interfaces sit in no zone, so a `public -> trusted` policy never matches and firewalld silently drops the connection, while clients inside `trust.sources` connect fine. `.config.trust.interfaces` is the fix - it puts the named interfaces in the trusted zone:

```yaml
spec:
  config:
    trust:
      sources:
        - 192.0.2.0/24
      interfaces:
        - cilium_host
        - lxc+
```

A trailing `+` matches an interface-name prefix, firewalld's own wildcard syntax; the nftables backend translates it to its `*` equivalent. ufw has no interface wildcards, so it applies the exact names and skips wildcard entries.

The same warning applies as for sources, more so: all traffic arriving on a listed interface reaches the host unfiltered, and on a CNI's pod interfaces that means every pod on the node. List only interfaces the cluster's own workloads sit behind.

## Backends

| Backend     | Used when                                                                                                                                 | Notes                                                                                                                                                                               |
| ----------- | ----------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `firewalld` | the `firewalld` service is running                                                                                                        | Cluster trust is applied with ipsets in the `trusted` zone, and trusted interfaces are bound to it; ports become a `distro-exposed-ports` service on the `public` zone              |
| `ufw`       | `ufw` is installed and `ufw status` reports `active`                                                                                      | Cluster trust, trusted interfaces, and rules are applied with `ufw` commands; ports become a `cargoship-ports` application profile in `/etc/ufw/applications.d/cargoship`           |
| `nftables`  | `nft` is installed and either the `nftables` service is running or the host has an `/etc/nftables.conf` or `/etc/sysconfig/nftables.conf` | Everything cargoship writes, trusted-interface accepts included, lives in one table, `inet cargoship`, rendered to `/etc/cargoship/nftables.nft` and loaded in a single transaction |

Cargoship never runs `ufw enable`. A node whose ufw is inactive is left alone, because bringing up a default-deny firewall from a remote phase would cut the SSH connection cargoship is running over. Enable ufw yourself, with a rule that keeps SSH reachable, before pointing cargoship at the node.

A node whose only nftables content comes from kube-proxy or the CNI is deliberately not a match. Every node in a running cluster has a non-empty ruleset, so matching on that would claim hosts whose operator never configured a firewall at all.

### Choosing a backend

The node's operating system decides first. Each OS module names the firewall front end its distribution ships: firewalld on Enterprise Linux and SUSE, ufw on Debian and Ubuntu. Distributions that ship no front end -- Alpine, Arch, CoreOS, Flatcar, Slackware -- name none.

| The node's OS ships | And that front end is              | Cargoship configures                          |
| ------------------- | ---------------------------------- | --------------------------------------------- |
| firewalld or ufw    | running                            | that front end                                |
| firewalld or ufw    | installed, but stopped or inactive | nothing on the node                           |
| firewalld or ufw    | not installed                      | whichever backend matches, in the order above |
| no front end        | --                                 | whichever backend matches, in the order above |

The second row is the deliberate part. An operator who installed a front end and left it down has made a decision about the node's firewall posture, and cargoship does not take that decision away: it neither starts the service nor reaches past the stopped front end to write rules into the nftables underneath it, where the front end would overwrite them the moment it came up. Cargoship logs the node it skipped, and the apply continues.

This affects a stock Ubuntu node, which ships ufw installed and inactive. Run `ufw enable` on those nodes, with a rule that keeps SSH reachable, before `cargoship apply --firewall`.

The fallback match runs in the table order above, and nftables is last on purpose: firewalld and ufw are both front ends onto nftables, so a host running either would match the nftables backend as well. The nftables backend is for the hosts that never had a front end -- Debian and Arch nodes configured by hand, and the minimal or immutable images such as CoreOS and Flatcar that ship no firewall front end at all.

## Ports

The `.host.ports` list is the simple case, and it works the same on every backend. It opens a port, or an inclusive port range, to any source:

```yaml
spec:
  hosts:
    - hostname: distro-kc01
      role: controller
      host:
        ports:
          - port: 6443
            protocol: tcp
          - port: 30000-32767
            protocol: tcp
```

## Rules

The `.host.firewall.rules` list is the backend-neutral rule model. Each rule needs an `action`; every other field is a match, and an omitted match means "any".

| Field         | Meaning                                                                                                                                                                                          |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `name`        | Names the rule. It must be unique within a host, and cargoship uses it to name the files and rule comments it writes on the node. Cargoship derives one from the match fields when it is omitted |
| `action`      | `allow`, `deny`, or `reject`                                                                                                                                                                     |
| `direction`   | `in` (the default), `out`, or `forward`                                                                                                                                                          |
| `source`      | The address or CIDR traffic comes from                                                                                                                                                           |
| `destination` | The address or CIDR traffic goes to                                                                                                                                                              |
| `ingress`     | Where forward traffic enters. Forward rules only                                                                                                                                                 |
| `egress`      | Where forward traffic leaves. Forward rules only                                                                                                                                                 |
| `port`        | A port, or an inclusive `low-high` range. A port match also needs a `protocol`                                                                                                                   |
| `protocol`    | `tcp`, `udp`, `sctp`, or `dccp`                                                                                                                                                                  |

```yaml
spec:
  hosts:
    - hostname: distro-kc01
      role: controller
      host:
        firewall:
          rules:
            - name: allow-metrics
              action: allow
              source: 10.0.0.0/8
              port: "9100"
              protocol: tcp
            - name: ingress-http
              action: allow
              direction: forward
              ingress: public
              egress: trusted
              port: "80"
              protocol: tcp
```

### Rules on a profile

Rules can also be set on a profile, under `.spec.config.profiles.<name>.host.firewall.rules`. Every host that selects the profile gets them. This is the usual place for a rule that belongs to a role rather than to one machine, e.g. opening the API server port on every control-plane node.

```yaml
spec:
  config:
    profiles:
      control:
        host:
          ports:
            - port: 6443
              protocol: tcp
          firewall:
            rules:
              - name: allow-metrics
                action: allow
                source: 10.0.0.0/8
                port: "9100"
                protocol: tcp
  hosts:
    - hostname: distro-kc01
      role: controller
      profile: control
      host:
        firewall:
          rules:
            - name: allow-backup
              action: allow
              source: 10.0.9.4
              port: "2049"
              protocol: tcp
```

The host above ends up with both rules. Firewall rules union with the profile's rather than replacing them, so a host can add one rule of its own without giving up the baseline its profile sets. Rules are matched by `name`, and a host rule wins over a profile rule of the same name -- that is how a host overrides one rule from its profile, or turns a profile `allow` into a `deny` for itself.

Rules with no `name` are matched by their fields instead, so a host that repeats a profile rule verbatim still only gets it once. Name your rules if you intend to override them.

The rest of `.host` still replaces rather than unions: a host that lists any `ports` of its own inherits none of its profile's, and the same holds for the legacy `policy` map.

### How rules land on each backend

The backends express the same rule differently, and two fields mean something slightly different on each.

| Rule                                           | firewalld                                                                                    | ufw                                                                     | nftables                                                                                                             |
| ---------------------------------------------- | -------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| `direction: in` or `out` with an address match | A rich rule on the `public` zone                                                             | `ufw allow in ...` / `ufw allow out ...`                                | A rule in the `input` or `output` chain, matching on `ip saddr` or `ip6 saddr`                                       |
| `direction: in` with only a port match         | `firewall-cmd --add-port` on the `public` zone. Only `action: allow` is expressible this way | `ufw allow in from any to any port ...`                                 | A `tcp dport` or `udp dport` rule in the `input` chain                                                               |
| `direction: forward`                           | A policy file in `/etc/firewalld/policies`, where `ingress` and `egress` name **zones**      | `ufw route allow ...`, where `ingress` and `egress` name **interfaces** | A rule in the `forward` chain, where `ingress` and `egress` name **interfaces** matched with `iifname` and `oifname` |

Because `ingress` and `egress` name zones on firewalld and interfaces on the other two, a forward rule is the one part of the model that is not portable across a mixed-OS cluster. Set forward rules on a profile that only matches hosts of one OS family.

## Idempotency

Every backend can be applied repeatedly without accumulating rules. On firewalld, cargoship writes the same ipset, service, and policy files each run and lets `firewall-cmd` skip what is already present. The service file is rewritten whole, so a port dropped from `.host.ports` closes, and dropping the last one takes the service off the `public` zone and deletes the file. One asymmetry to know: like the trusted-zone source bindings, a trusted interface is added but not removed when it leaves the configuration - drop one by hand with `firewall-cmd --permanent --zone=trusted --remove-interface=<name>`. The ufw and nftables backends remove dropped entries themselves. On ufw, cargoship records the rules it applied in `/var/lib/cargoship/ufw.rules`; on the next run, any rule in that file that the current inventory no longer asks for is deleted from ufw before the current rules are applied. Rules cargoship owns are tagged with a `cargoship:` comment, visible in `ufw status`, so they can be told apart from rules added by hand. Rules added by hand are never touched.

On nftables, idempotency needs no state file: the rendered ruleset is cargoship's whole desired state, and it is loaded with an `add table`, `delete table`, and redefinition of `inet cargoship` in one transaction, so a rule the current inventory dropped is gone once the transaction commits. The `add` before the `delete` is what keeps the script working on a node cargoship has not configured before.

## nftables and the cluster's own rules

Kube-proxy in nftables mode, and every CNI, keep their service and network policy rules in the same subsystem cargoship writes to. Cargoship never flushes the ruleset and never reads or writes a table other than its own, because a global flush would break cluster networking until those components resynced.

Two consequences are worth knowing. Every base chain cargoship writes has an `accept` policy, the same reason cargoship never runs `ufw enable`: a default-drop policy applied from a remote phase would cut the connection cargoship is running over. And an `accept` in cargoship's chain ends only that chain, not the netfilter hook, so a rule in an operator's own table can still drop traffic cargoship allowed. Unlike firewalld's trusted zone, cargoship's trust is not the last word on a packet.

Cargoship's rules survive a reboot through an `include "/etc/cargoship/nftables.nft"` line added to whichever boot-time file the distro reads, `/etc/nftables.conf` or `/etc/sysconfig/nftables.conf`. That file is appended to, once, and never rewritten. A host with neither file gets a warning rather than an error: the rules are loaded for this boot, but nothing will reload them at the next one.

## Legacy firewalld policies

The older `.host.policy` map still works and is still firewalld-only. It maps a policy name to a firewalld policy written verbatim to `/etc/firewalld/policies/<name>.xml`:

```yaml
spec:
  hosts:
    - hostname: distro-kc01
      role: controller
      host:
        policy:
          k8s-forward:
            target: ACCEPT
            ingress:
              name: public
            egress:
              name: trusted
            ports:
              - port: "80"
                protocol: tcp
```

A policy whose `egress` names the `trusted` zone only matches forwarded traffic when the packet's egress interface is bound to that zone - firewalld classifies egress by interface, not by destination address - so a policy like the one above needs the CNI's interfaces in `.config.trust.interfaces`; see [Trusting interfaces](#trusting-interfaces).

Prefer a `direction: forward` rule under `.host.firewall.rules` for new configuration; it does the same thing on firewalld and also works on ufw and nftables hosts.

## Adding a backend

A backend is a `firewall.Backend` implementation in `pkg/firewall`: a `Name`, a `Detect` that reports whether the backend manages a given node, an `Installed` that reports whether the firewall is present on the node at all, and an `Apply` that makes the node match a `firewall.Plan`. Register it in the `backends` list in `pkg/firewall/firewall.go`, in match order, and the apply phase picks it up with no further wiring.

A backend that is a distribution's own front end also needs the OS modules for that distribution to return its `Name` from `PreferredFirewall`, in `types/os/linux`. That method is declared on each leaf OS module rather than on a shared base such as `EnterpriseLinux`, because those modules embed both their base and `configurer.Linux` at the same depth, which leaves a method promoted from either one ambiguous.
