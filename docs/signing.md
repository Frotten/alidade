# YubiKey commit signing

Alidade commits should be signed by a hardware-backed SSH key on the YubiKey.
The existing global config already uses SSH signing:

```
gpg.format=ssh
user.signingkey=~/.ssh/id_ed25519.pub
commit.gpgsign=true
tag.gpgsign=true
gpg.ssh.allowedSignersFile=~/.config/git/allowed_signers
```

That key is a software key. The goal is to replace it with a FIDO2 resident key
stored on the YubiKey, used for both `git push` and commit signing.

> Current state at scaffold time: no YubiKey is visible (`ykman info` reports no
> device) and `~/.ssh/id_ed25519_sk` does not exist yet. Complete the steps
> below with the key inserted.

## 1. Verify the device

```sh
ykman info
lsusb | grep -i yubico
ssh-keygen -K        # downloads any existing resident keys into the cwd
```

If `ykman info` fails, the key is not inserted or USB passthrough is missing
(relevant in VMs and containers).

## 2. Generate the hardware key

```sh
ssh-keygen -t ed25519-sk \
  -O resident \
  -O verify-required \
  -O application=ssh:alidade \
  -f ~/.ssh/id_ed25519_sk
```

- `-O resident` makes the key discoverable; `ssh-keygen -K` recovers it on a
  new machine.
- `-O verify-required` requires the FIDO2 PIN plus a touch for every
  signature. Drop this flag if you want touch-only.
- The path matches `IdentityFile ~/.ssh/id_ed25519_sk` already present in
  `~/.ssh/config`, so auth and signing share one key.

## 3. Register the public key with GitHub

```sh
cat ~/.ssh/id_ed25519_sk.pub
```

Add it twice in GitHub → Settings → SSH and GPG keys:

1. **New SSH key → Authentication Key** — for `git push` / `git pull`.
2. **New SSH key → Signing Key** — for verified commits.

GitHub treats these as separate purposes, so the same public key is added in
both places.

## 4. Point git at the hardware key

```sh
git config --global user.signingkey ~/.ssh/id_ed25519_sk.pub
git config --global gpg.format ssh
git config --global commit.gpgsign true
git config --global tag.gpgsign true
```

## 5. Fix the allowed-signers principal

`~/.config/git/allowed_signers` currently trusts the software key for the
placeholder principal `you@example.com`, which does not match
`user.email=blake@blakeridgway.com`. Replace the placeholder and append the
hardware key:

```sh
sed -i 's/^you@example\.com /blake@blakeridgway.com /' ~/.config/git/allowed_signers
echo "blake@blakeridgway.com $(cat ~/.ssh/id_ed25519_sk.pub)" >> ~/.config/git/allowed_signers
```

## 6. Verify

```sh
ssh -T git@github.com          # Hi blakeridgway! ...
```

Then test signing in a throwaway repo:

```sh
tmp=$(mktemp -d)
git -C "$tmp" init -q
git -C "$tmp" -c user.name=test -c user.email=blake@blakeridgway.com \
  commit --allow-empty -m "signed" 
git -C "$tmp" log --show-signature -1
```

The log should report `Good "git" signature for blake@blakeridgway.com`.

## Troubleshooting

| Symptom | Cause / fix |
|---|---|
| `no such identity: ~/.ssh/id_ed25519_sk` | Key not generated yet; run step 2. |
| `Permission denied (publickey)` | Public key not added as an Authentication Key, or agent not loaded (`ssh-add -l`). |
| `Good signature` not shown locally | `allowed_signers` principal does not match `user.email`. |
| Signature prompts for PIN every time | Expected with `-O verify-required`. |
| Device not found in a VM/container | USB passthrough is not enabled. |

## Alternative: OpenPGP applet

If you prefer GPG over SSH signing, configure the YubiKey's OpenPGP applet with
`gpg --card-edit`, then set `gpg.format=openpgp` and
`user.signingkey=<fingerprint>`. SSH signing is recommended here because it is
already configured and matches the `IdentityFile` in `~/.ssh/config`.
