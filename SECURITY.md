# Security

What Thyme trusts, what it does not, and what it leaves open. The rules
themselves are in [docs/SPECIFICATION.md](docs/SPECIFICATION.md), section 11.

## Threat model

Thyme runs as the signed in user, asks for nothing more, and never uses the
network. It keeps no secret, password or token, and sends nothing anywhere.

| Input from outside | How it is treated |
|---|---|
| The settings file | read up to 4096 bytes, then every field is checked; a bad field takes its default, and a file that cannot be understood is never saved over |
| Window messages, on Windows | any program of the same user can send them, so a display scaling Thyme cannot draw at is refused |
| The system's contrast and transparency settings | only decide whether the glow is drawn; one that cannot be read changes nothing |
| The start at sign in state | read from the system each time the menu opens, and never changed when it cannot be read |

What is stored is the settings and a log, in the user's own folder. The log holds
no setting's contents, label, zone name or path.

The checks that hold this in place are in [TESTING.md](TESTING.md): the offline
check on Go and native code, the fuzzing of the settings parser, and the scan for
known vulnerabilities.

## Accepted risks

Recorded in the security pass of 13 October 2026, in
`docs/evaluation/ACTUAL_CONTRACT_EVALUATION.md`:

- Another program run by the same user can open the menu, close the widget, or stop
  Thyme starting. It could already do anything Thyme can.
- The Windows program is not signed and no checksum is published, so a downloaded
  copy cannot be verified. Start with Windows runs whatever is at the recorded path.
- `Thyme.app` is signed only for the Mac it is built on, and is not notarised.

## Limitations

- The offline check on native code matches names. It would not see a call whose name
  is put together while the program runs.
- On Windows a temporary folder reached through a symbolic link or junction is not
  recognised as temporary.
- Nothing here protects against someone who can already use the signed in account.

## Reporting a problem

Use the repository's Security tab on GitHub if it offers private reporting.
Otherwise open an issue that says only that there is a security problem, without
the details.
