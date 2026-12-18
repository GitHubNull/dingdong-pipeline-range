# Legal Disclaimer

> 中文版：[法律免责声明](DISCLAIMER.md)
>
> Dingdong Pipeline Range ("the Software") is a companion testing range for the
> Pipeline features of [Dingdong](https://github.com/GitHubNull/rustDingdong),
> released under the GNU Affero General Public License v3.0 (AGPL-3.0; see
> [LICENSE](LICENSE) for the full text).

## 1. Permitted Use

The Software is a **local-only testing target** for verifying encryption/decryption,
encoding, field location, interception and replay behavior of HTTP proxy pipelines.
It may be used **only** for:

- functional verification, regression testing and educational demonstrations of
  your own or explicitly authorized Dingdong pipeline configurations on
  **loopback interfaces (127.0.0.1 / localhost / ::1)**;
- security research and development debugging within an authorized scope in
  conjunction with the Dingdong proxy (default `127.0.0.1:8080`).

**Strictly prohibited**: any use for unauthorized intrusion, scanning, sniffing,
data exfiltration, sabotage, denial of service, access-control bypass, or any
other purpose that violates applicable laws or regulations.

## 2. Public Test Keys and Data Safety

- All symmetric keys, IVs, nonces, RSA / SM2 key pairs, salts and seeds bundled
  with the Software are **public constants** intended solely for deterministic
  testing. They provide **no confidentiality** and must never be used to protect
  real production data, credentials or assets.
- By default the server binds to loopback only. If you override `--host` (e.g.
  `0.0.0.0`) to expose the service to a LAN or the Internet, anyone can read all
  test keys, send requests and inspect recorded traffic. You bear all resulting
  risks.
- Inspector records and runtime logs live in in-memory ring buffers and are
  cleared on restart without being written to disk. Files you explicitly export
  via "Export JSON" or CLI redirection are your own responsibility.
- The MCP `send` tool and CLI only allow requests to `/api/lab/*` on the range
  and loopback proxies; no file-system or command-execution capability is
  provided. Do not attempt to bypass these restrictions.

## 3. Authorization and Compliance

- You must independently ensure that you hold valid authorization (written
  consent, contract, or an equivalent legal basis) for every target you test.
- You are solely responsible for complying with all applicable laws and
  regulations, including but not limited to the Cybersecurity Law of the
  People's Republic of China and Articles 285 and 286 of the Criminal Law of
  the People's Republic of China, as well as any other applicable local
  legislation.
- Additional compliance assessments are required for critical information
  infrastructure, cross-border data transfer and personal data scenarios.

## 4. No Warranty

The Software is provided "AS IS", without warranty of any kind, express or
implied, including but not limited to the warranties of merchantability,
fitness for a particular purpose, title and non-infringement (AGPL-3.0 §§15-16).
You bear all risks arising from the use of, or inability to use, the Software.

## 5. Limitation of Liability

In no event shall the authors, maintainers or contributors be liable for any
direct, indirect, incidental, special, punitive or consequential damages arising
from the use of or inability to use the Software, including but not limited to
data loss or leakage, business interruption, loss of profits, legal disputes and
administrative penalties (AGPL-3.0 §17).

## 6. User Responsibility

Any use that violates the law or infringes third-party rights is the sole
responsibility of the user and is in no way attributable to, authorized by,
endorsed by or supported by the authors, maintainers or contributors.

## 7. Third-Party Open-Source Components

The Software includes third-party open-source components, each governed by its
own license; this repository's AGPL-3.0 license does not alter their terms:

- Backend (Go): `github.com/tjfoc/gmsm` (Apache-2.0),
  `github.com/klauspost/compress` (BSD-3-Clause), `github.com/andybalholm/brotli` (MIT).
- Frontend (Vue 3 / Vite / Vitest): `vue`, `vite`, `vitest`, `@vitejs/plugin-vue`,
  `@vue/test-utils`, `jsdom` (MIT), `typescript` (Apache-2.0), etc. Exact versions
  and licenses are recorded in `src/frontend/pnpm-lock.yaml` and upstream repos.

## 8. Export Control and Sanctions

You must ensure that your use of the Software does not violate any applicable
export control or economic sanctions laws.

## 9. Name and Trademarks

The name, icons and marks of the Software identify this project only. Without
prior written permission, they must not be used to suggest that the authors or
maintainers endorse, guarantee or are affiliated with any third-party product or
service.

## 10. Changes and Severability

This disclaimer may be updated as the project evolves; the latest version in this
repository prevails. If any provision of this disclaimer is held invalid or
unenforceable, the remaining provisions shall remain in full force and effect.

---

Last updated: 2026-12-19
