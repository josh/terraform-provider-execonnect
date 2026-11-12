# terraform-provider-execonnect

Terraform provider for managing the endpoints an exe.dev connection publishes. It talks to the [execonnect](https://github.com/boldsoftware/exe.dev/tree/main/execonnect) daemon over its local control socket, and each `execonnect_endpoint` maps a name to an upstream URL. The provider does the same job as `execonnect endpoint add`, `update` and `remove`.

See exe.dev's [External Connections guide](https://exe.dev/docs/integrations-external-connections) for enrolling a connection and how endpoints are reached from exe.dev VMs.

## Usage

```terraform
provider "execonnect" {
  socket = "/var/lib/execonnect/state/control.sock"
}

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
