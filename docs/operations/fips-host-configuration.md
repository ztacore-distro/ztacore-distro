# Host-Level FIPS Configuration (Opt-In)

These steps configure a **customer-managed host** kernel and OpenSSL installation. They are opt-in and are **not** a claim that ZTA Core images, Go binaries, or the complete system are system-FIPS modules or validated products. ZTA Core's own binaries use the native Go cryptographic module linked at build time (`GOFIPS140=v1.26.0`); host configuration is a separate layer.

## 1. Kernel FIPS mode (FP-16)

On hosts you manage, add `fips=1` to the kernel command line through GRUB. A typical approach is to edit `/etc/default/grub` so the relevant line reads:

```text
GRUB_CMDLINE_LINUX="quiet fips=1"
```

Regenerate the GRUB configuration with the distribution's tool (for example `grub2-mkconfig -o /boot/grub2/grub.cfg` or `update-grub`), then reboot. Verify after reboot that `/proc/cmdline` contains `fips=1`. Confirm the change with your distribution's documentation before applying it to production hosts; this document does not modify any host.

## 2. OpenSSL FIPS provider (FP-17)

Copy [the example config](../examples/fips/openssl.cnf.example) to the host's OpenSSL configuration path. It contains:

- `.include /etc/ssl/fipsmodule.cnf`
- `openssl_conf = openssl_init`
- `providers = provider_sect` in `[openssl_init]`
- `fips = fips_sect` in `[provider_sect]`

Generate `/etc/ssl/fipsmodule.cnf` **on the target host** with `openssl fipsinstall`, using the FIPS provider module shipped by that distribution. Do not copy or commit a generated `fipsmodule.cnf`; its contents are host-specific. After configuration, inspect the result with `openssl list -providers`.

## 3. Read-only observation

Use the checker to record what a host actually configures:

```bash
python3 scripts/fips-host-config-check.py \
  --grub /etc/default/grub \
  --openssl-config /etc/ssl/openssl.cnf \
  --output dist/fips-host-config-check.json
```

It reads files only; it does not enable FIPS mode or change any configuration. The report contains three checks:

| Check ID | Meaning of `pass` |
|----------|-------------------|
| `host.kernel.fips-arg` | `fips=1` is present on `GRUB_CMDLINE_LINUX` or `GRUB_CMDLINE_LINUX_DEFAULT` |
| `host.openssl.provider-include` | the config includes a host-generated `fipsmodule.cnf` |
| `host.openssl.provider-activation` | `openssl_conf = openssl_init`, `providers = provider_sect` inside `[openssl_init]`, and `fips = fips_sect` inside `[provider_sect]` are present |

Statuses are `pass`, `fail`, `unknown`, `not_observed`, or `not_applicable`. A missing input file produces `not_observed`, never `pass`. A configuration observation is not evidence of cryptographic module validation.

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.
