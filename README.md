# Betterstatus

Automatically generates monitors and status page entries in Betterstack for a new service leveraging
[Betterstack APIs](https://betterstack.com/docs/uptime/start/)

In particular Betterstack APIs are used to create:

- a monitor group
- all the relevant monitors for services
- a status page section
- all the relevant status page entries

## Usage

```bash
USAGE
  betterapi [flags]

Step by step caller of Betterstack Api to generate Monitors and Status Page entries in Betterstack website

FLAGS
  -extra-path ...               path for importing additionial services
  -fqdn myservice.example.com   fully qualied domain name to be applied to default monitors
  -group "my-service"           name of group of monitors to be created
  -prefix My Service            prefix name applied to monitors
  -token ...                    [REQUIRED] auth token for calling Betterstack APIs
```
