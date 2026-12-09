# Getting started

Three steps to a working dongle.

## Step 1 — Prerequisites

dongle uses the Azure CLI to download plugins, so you need it installed and
signed in.

1. Install the Azure CLI:
   - **Windows:** Company Portal → **Azure CLI** → **Install**.
     <!-- TODO: confirm exact portal listing name. -->
     - *Optional:* Company Portal → **WSL** → install Ubuntu with WSL
       (`wsl --install -d Ubuntu`), then follow the [Linux](#linux) steps
       inside Ubuntu.
   - **macOS:** `brew install azure-cli`
   - **Linux:** follow Microsoft's
     [install guide for your distribution](https://learn.microsoft.com/cli/azure/install-azure-cli-linux).
     On Debian or Ubuntu, for example:

     ```sh
     curl -sL https://aka.ms/InstallAzureCLIDeb | sudo bash
     ```
2. Add the Azure DevOps extension:

   ```sh
   az extension add --name azure-devops
   ```

3. Sign in:

   ```sh
   az login
   ```

<!-- TODO: how to request access to the dongle feeds, if not granted by default. -->

## Step 2 — Installation

dongle runs on **macOS, Windows and Linux**, each on both **arm64**
(Apple silicon, ARM) and **amd64** (Intel, x64). Every plugin is published
for all six of these combinations, and dongle picks the right plugin build
for you automatically when you install it: you never choose an
architecture for a plugin.

### macOS and Windows

- **macOS:** Self Service → **dongle** → **Install**.
- **Windows:** Company Portal → **1ES CLI** → **Install**.
  <!-- TODO: confirm exact portal listing name. -->

To update later, click **Update** in the same app. The portal adds `dongle`
to your `PATH`.

### Linux

There's no app portal on Linux: download the dongle executable from the
dongle feed with the Azure CLI you set up in Step 1, then put it on your
`PATH`.

<!-- TODO: fill in the real Azure DevOps organization, project and host
     feed name (HOST_FEED in the dongle repo's azure-pipelines-release.yml). -->

1. Find your CPU architecture. `uname -m` prints `x86_64` on amd64 and
   `aarch64` (or `arm64`) on arm64. This sets `ARCH` for the next steps:

   ```sh
   case "$(uname -m)" in
     x86_64) ARCH=amd64 ;;
     aarch64|arm64) ARCH=arm64 ;;
     *) echo "unsupported architecture: $(uname -m)" ;;
   esac
   ```

2. Download the latest release of the matching build, `dongle-linux-amd64`
   or `dongle-linux-arm64`. `--version "*"` always fetches the newest
   version in the feed, so you never need to look the version up:

   ```sh
   az artifacts universal download \
     --organization https://dev.azure.com/<TODO-ORG> \
     --project <TODO-PROJECT> \
     --scope project \
     --feed <TODO-HOST-FEED> \
     --name "dongle-linux-$ARCH" \
     --version "*" \
     --path ./dongle-download
   ```

3. Make it executable, rename it to `dongle` and move it onto your `PATH`:

   ```sh
   chmod +x "./dongle-download/dongle-linux-$ARCH"
   mkdir -p ~/.local/bin
   mv "./dongle-download/dongle-linux-$ARCH" ~/.local/bin/dongle
   rm -rf ./dongle-download
   ```

4. If `~/.local/bin` isn't on your `PATH` yet (`echo $PATH` to check), add
   it to your shell profile (`~/.bashrc`, `~/.zshrc`, ...):

   ```sh
   export PATH="$HOME/.local/bin:$PATH"
   ```

Pick the build that matches your CPU. dongle selects plugin builds for
the architecture it was itself built for, so an amd64 dongle on an arm64
machine (or the reverse) would install the wrong plugin builds.

To update dongle later, repeat steps 1 to 3: the same commands fetch the
newest version.

## Step 3 — First run

Open a new terminal and check that dongle is installed:

```sh
dongle --version
```

```
dongle    1.0.0
index     not initialized

installed plugins: none
```

dongle isn't set up yet: `--version` (like `--help`) only reports what's on
your machine and never contacts the feed.

The first time you run **any other command**, dongle sets itself up before
running it: it downloads the plugin index from the feed and installs the
default plugins. This happens only once and takes a few seconds. **It needs
network access and the `az login` from
[Step 1](#step-1--prerequisites)**. For example, list the available plugins:

```sh
dongle search
```

```
✓ Downloaded plugin index 1.4.0
✓ Installed tacho 1.2.0
✓ Installed bell 0.3.1
✓ Initialization complete.
```

followed by the list of available plugins. Run `dongle --version` again to
see what was installed:

```
dongle    1.0.0
index     1.4.0

installed plugins:
  bell    0.3.1
  tacho   1.2.0
```

(Your versions and default plugins may differ.)

If you see `couldn't reach the feed to initialize dongle`, check your
connection and that you're signed in (`az login`), then run the command
again: nothing was changed, and dongle starts the setup over.

You're ready. Next, find and install plugins:
[Use dongle commands](../how-to/use-commands.md).
