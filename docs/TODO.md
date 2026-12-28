- [ ] Better handling of `dtools stop` / `dtools kill`

## Bug fixes (found while aligning the README with 3.9.0)

- [ ] **containerd backend ignores the blacklist**: `rmc`, `rmi`, `system rms` and `system clean` remove blacklisted resources, and `-B` has no effect. The REST backend checks `blacklist.IsResourceBlackListed()` (`containers/remove.go`, `images/remove.go`, `system/dockerclean.go`); the containerd one never does (`backend/containerdbackend/`: `containerService.Remove`, `imageService.Remove`, `systemService.RmContainers`, `systemService.Clean`). Once fixed, drop the containerd warnings from the README (capability matrix and *Blacklist feature*)
- [ ] **No way to configure TLS for the daemon connection**: `--tls` only switches to HTTPS against the system CA store. The plumbing exists (`TLSCACert`, `TLSCert`, `TLSKey`, `TLSSkipVerify` in `cmd/types.go`, passed by `restConfigFromFlags()` to `rest.buildTLSConfig()`), but no flag sets those variables, so mutual TLS, a private CA or skipping the verification are impossible. Register the global flags (e.g. `--tlscacert`, `--tlscert`, `--tlskey`, `--tlsverify`/`--insecure-skip-verify`, maybe honouring `DOCKER_CERT_PATH` / `DOCKER_TLS_VERIFY`), then document them in the README *TLS* section
- [ ] **`exec` parses the container command's flags as its own**: `dtools exec web ls -la` fails with `unknown shorthand flag: 'l'`, only `dtools exec web -- ls -la` works. Add `execCmd.Flags().SetInterspersed(false)` in `cmd/extra_commands.go`, as `run` does, then remove the *Argument ordering* note from the README `exec` section
- [ ] **Leftovers of a `run` → `run_build` rename**, both visible in `dtools -h`:
  - `run` has a stray `run_build` alias (`cmd/run_build_commands.go`)
  - the `--host` / `-H` help text says `unix:///var/run_build/docker.sock` instead of `unix:///var/run/docker.sock` (`cmd/root.go`)
