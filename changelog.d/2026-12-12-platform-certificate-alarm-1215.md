### Added — `n4_station_health` platform: whether a certificate expiry will alarm, and whether each service serves the certificate it was asked to (#1215)

- Each `store: "station"` entry of `platform.certificates` gains `alarm` `{present, alarm_class, low_limit_days}` (the alarm extension under its expiry point; a stock point has none, so `present` is `false`), and `used_in` (the `usedIn` slot as the station writes it). A slot the station does not return is `null` with a note.
- New warning `certificate <alias> (station store): nothing on this station will alarm when this certificate expires`, added beside the expiry warning, never merged into it.
- New item `platform.served` `[{service, requested, returned, status}]` from the `serverCertificateHealth` slot of the FoxService and the WebService, and a warning when a service asked for one certificate and serves another (the fallback to `default`).
- The extra reads are slot loads under `Services/SecurityService/certificates` (now three levels deep), of each alarm extension and of the two services, sent only with `platform=true`. Without `platform` the reply is unchanged.
- Not run on a station: the slot names below the alarm extension and below `serverCertificateHealth` (the lab proof of the issue).
