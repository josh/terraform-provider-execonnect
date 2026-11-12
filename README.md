# terraform-provider-execonnect

Terraform provider for managing the endpoints an exe.dev connection publishes. It talks to the control API of the [execonnect](https://github.com/boldsoftware/exe.dev/tree/main/execonnect) daemon, and each `execonnect_endpoint` maps a name to an upstream URL. The provider does the same job as `execonnect endpoint add`, `update` and `remove`.

See exe.dev's [External Connections guide](https://exe.dev/docs/integrations-external-connections) for enrolling a connection and how endpoints are reached from exe.dev VMs.

## Connecting to the daemon

The provider takes exactly one of these.

`socket` is the daemon's control socket. Use it when Terraform runs on the same machine as the daemon:

```terraform
provider "execonnect" {
  socket = "/run/execonnect/control.sock"
}
```

`base_url` is an HTTP URL that forwards to that socket. Use it when the daemon runs somewhere else, such as a pod in a cluster:

```terraform
provider "execonnect" {
  base_url = "http://execonnect-control.example.svc:8080"
}
```

The daemon serves its control API only on a Unix socket, so `base_url` needs a forwarder beside it. For example, start the daemon with `--socket` on a volume it shares with a sidecar that runs:

```sh
socat TCP-LISTEN:8080,fork,reuseaddr UNIX-CONNECT:/run/execonnect/control.sock
```

The control API has no authentication. Anyone who can reach the socket or the forwarder can change endpoints, so restrict access with file permissions or network policy.

## Usage

```terraform
resource "execonnect_endpoint" "git" {
  name = "git"
  url  = "http://git.example.com:3000"
}

resource "execonnect_endpoint" "cache" {
  name            = "cache"
  url             = "https://10.0.0.5:8443"
  tls_server_name = "cache.example.com"
}
```

Changing `name` replaces the endpoint. Changing `url` or `tls_server_name` updates it in place. An endpoint removed outside Terraform drops out of state on the next refresh and is recreated on apply.
