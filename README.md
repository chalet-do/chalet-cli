# chalet

Connect Claude to your [Chalet](https://chalet.do). Claude can then look things
up in Chalet for you and, if you allow it, change them.

## Install

**macOS and Linux**, with [Homebrew](https://brew.sh):

    brew install chalet-do/tap/chalet

**With [mise](https://mise.jdx.dev)**:

    mise use -g github:chalet-do/chalet-cli

By default, mise installs a release only once it is 24 hours old.

**Windows**, with [Scoop](https://scoop.sh):

    scoop bucket add chalet-do https://github.com/chalet-do/homebrew-tap
    scoop install chalet

**Debian, Ubuntu, Fedora or RHEL**: download the `.deb` or `.rpm` for your
system from the [latest release](https://github.com/chalet-do/chalet-cli/releases/latest),
and install it:

    sudo apt install ./chalet_*.deb     # Debian, Ubuntu
    sudo dnf install ./chalet_*.rpm     # Fedora, RHEL

**Without a package manager** (Linux, Windows): download the archive for your
system from the same page, unpack it, and move `chalet` (`chalet.exe` on
Windows) to a folder on your `PATH`.

A file from the release page carries a signed record of the commit and the run
that built it, which the [GitHub CLI](https://cli.github.com) checks:

    gh attestation verify chalet_*.tar.gz --repo chalet-do/chalet-cli

Check that it works:

    chalet --version

## Sign in

1. In Chalet, open **Settings › Access tokens** and generate a token. A *Read*
   token lets Claude look; a *Read and write* token lets it change things too.
2. Sign in, and paste the token when asked:

       chalet auth login

The token is kept in your system's keychain. If it reaches more than one
account, add `--account` with the account's number, as in `/1/` in your Chalet
links.

    chalet auth status    # who you are signed in as
    chalet auth logout    # forget the token, then revoke it in Chalet too

## Connect Claude Code

    claude mcp add --scope user chalet -- chalet mcp

Add `--read-only` to let Claude only read.

## Connect Claude Desktop

In Claude Desktop, open **Settings › Developer › Edit Config**, and add chalet
to `claude_desktop_config.json` with its full path:

```json
{
  "mcpServers": {
    "chalet": {
      "command": "/opt/homebrew/bin/chalet",
      "args": ["mcp"]
    }
  }
}
```

`which chalet` prints the path on macOS, and `where.exe chalet` on Windows
(write each `\` in it as `\\`). With mise, use its shim instead,
`~/.local/share/mise/shims/chalet` with your home folder written out, so the
path stays the same after an upgrade. Then quit and reopen Claude Desktop.

## More than one account

Connect each account as its own profile. One token reaches every account you
are in, so paste the same token each time:

    chalet auth login --profile work --account 2
    claude mcp add --scope user chalet-work -- chalet mcp --profile work

In Claude Desktop, add a second entry beside `chalet` with
`"args": ["mcp", "--profile", "work"]`. Each server tells Claude which account
it reaches, and Claude asks when a request does not say.

## Sign in as an agent

An agent is a member of a Chalet account in its own name, and acts for the
person who added it. On the agent's page in **Settings › AI agents**, under
**Using something other than Claude?**, **Connect** shows a client ID and a
secret, once. Sign in with both, the ID first:

    chalet auth login --agent --profile claude
    claude mcp add --scope user chalet-claude -- chalet mcp --profile claude

chalet keeps both in the keychain, trades them with Chalet for a token of an
hour, and trades them again before the hour ends. A runtime with no keychain,
such as a cloud environment, sets `CHALET_CLIENT_ID` and
`CHALET_CLIENT_SECRET` instead of signing in. chalet then reaches
https://chalet.do as the agent, unless `--profile` or `CHALET_PROFILE` names
a profile.

**Disconnect** on the agent's page ends the secret and every token it bought.

## What Claude can do

- Claude reaches only what you can reach in Chalet.
- With `--read-only`, Claude only reads. A *Read* token never writes,
  whatever the flag says.
- Claude sees the pictures in Chalet — a screenshot in a card, a to-do, a
  comment or a chat line — as smaller copies that Chalet makes for it. Your
  token goes only to your Chalet, never to where the files are stored.
- Claude can put files from your computer into Chalet's Docs & Files: it
  names each file's full path, and chalet sends it up. chalet sends a file
  only from your Downloads, Desktop and Documents folders and the system's
  temporary one, and never a hidden file. To choose the folders yourself, name
  them all: `chalet mcp --files ~/Downloads,~/Pictures/Venues`.
- Claude never trashes or archives anything by itself. It opens Chalet's
  confirm page in your browser, and nothing happens until you click there. The
  link works for ten minutes, and only for you.

## When something does not work

    chalet doctor

It checks your sign-in, your token, that Chalet answers, where the token is
kept, and whether a newer chalet is out. Each line says `ok`, `warning` or
`problem`, and what to do. `--json` prints the same as JSON.

## Update and remove

    brew upgrade chalet         # Scoop: scoop update chalet
    brew uninstall chalet       # Scoop: scoop uninstall chalet

    mise upgrade github:chalet-do/chalet-cli
    mise unuse -g github:chalet-do/chalet-cli

When you remove chalet, revoke its token in Chalet's settings as well.
