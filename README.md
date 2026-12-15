# DeskTV

**Switch a Windows gaming PC between your desk and your TV with one click or a controller shortcut.**

Leave the HDMI cable plugged in. DeskTV remembers two layouts, one for your monitors and one for your TV. When you sit down on the couch, one shortcut can wake the TV, select HDMI 1, turn off the desk displays in Windows, route sound to the TV and open Steam Big Picture. Use the same shortcut to return to your desk.

**Windows 10/11 x64** · **0.1.0 preview** · [Setup](#first-run) · [TV support](#tv-compatibility) · [Recovery](#recovery) · [Build](#build-from-source)

> [!IMPORTANT]
> Keep a keyboard nearby for the first switch. After setup, **Ctrl + Alt + D** restores the desk while DeskTV is running. Windows can detect a TV even when it is showing the wrong input.

## Install

1. Download **DeskTV-Setup-0.1.0-x64.exe** from the GitHub release assets. This preview is unsigned. Check the publisher's release checksum before running it. If Windows blocks the file, verify its origin before proceeding.
2. Run the installer under your usual Windows account. It installs in `%LOCALAPPDATA%\Programs\DeskTV`.
3. Choose whether to start DeskTV at sign-in and whether to add a desktop shortcut. Both options start unchecked. Choose sign-in if you want controller or keyboard shortcuts available after restarting.
4. Leave **Start DeskTV and set up missing display profiles** checked and click **Finish**. If both profile files already exist, DeskTV starts in the notification area.

**Upgrading from the ZIP version?** Right-click the old tray icon and choose **Exit DeskTV**. Close settings and setup windows. Remove any old DeskTV shortcut you put in `shell:startup` and replace old taskbar pins with the installed shortcuts. The installer reuses your profiles, pairing and preferences. Keep the old folder until you have tested the installed copy.

## First run

Turn on the TV, select the PC's HDMI input and keep all monitors connected. You only need to arrange the two layouts manually once. You can reopen **Display setup** from Start or the tray menu.

| Step | In Windows Display settings | In DeskTV |
| --- | --- | --- |
| 1 · Desk | Click **Identify** to put a number on each active screen. Enable and arrange your desk monitors, set the main monitor and disconnect the TV in Windows. If the TV is already inactive, leave it that way. | Click **Refresh**. Check the names, connections, resolutions and refresh rates. For a three-monitor desk you should see three screens. Click **Use desk**. |
| 2 · TV | Enable the TV and use **Identify** again. Choose **Show only on** its number if available. Otherwise make the TV primary and disconnect each desk monitor in Windows. Choose the resolution and set the refresh rate under **Advanced display**. | Click **Refresh**. Check that the TV is the only screen listed. Click **Use TV**. |
| 3 · Test | Keep the TV on while the wizard returns to the desk. | Review both layouts and click **Finish**. Confirm the test. DeskTV saves both profiles after Windows reports the desk displays active twice in a row. |

Use **Display settings** in the wizard to jump back to Windows. Accept **Keep changes** during manual setup when the picture is correct. If two screens have identical names, use the numbers Windows shows on the physical screens. DeskTV checks the device identities and refuses to save a TV that is also in the desk layout. It cannot tell which physical screen you intended to use.

Closing setup leaves any manual Windows changes in place. The wizard keeps previous profiles until the final test succeeds and backs up replaced profiles with a `.bak` extension. Close the wizard before trying a normal switch.

## Everyday controls

| Action | How |
| --- | --- |
| Toggle PC / TV | Click the tray icon or press **Ctrl + Alt + T**. The icon indicates the active layout. |
| Go straight to the desk | Press **Ctrl + Alt + D** or launch **Restore desktop** from Start. |
| Go straight to the TV | Launch **Switch to TV** from Start. Pin either launcher to the taskbar for one-click access. |
| Change a layout | Right-click the tray icon and choose **Display setup**. Use **Save current as PC** or **Save current as TV** to update just one layout. |
| Change keyboard shortcuts | Right-click → **Keyboard shortcuts**. Select a binding, press the combination and save. Clear disables it. Keep a working restore shortcut. |
| Use a controller | Right-click → **Controller shortcut**. Pick **Menu + X** for a half-second hold, or record your own combination and choose a hold time. Save, release all buttons, then hold the combination. |

The controller editor shows live input and hold progress. Switching pauses while the editor is open. Xbox and XInput-compatible controllers can use up to four buttons. For a Steam Controller, use Steam Input to map a chord to your DeskTV keyboard shortcut if the controller does not appear in the editor. Avoid assigning both methods to the same press.

The tray app must be running for shortcuts. Launch **DeskTV** from Start if the icon is missing. The direct PC and TV launchers work independently.

## Optional settings

Start with a successful round trip using display switching alone. All integrations start off. Right-click → **Settings** to add them one at a time.

- **Audio output** selects a default playback device for each layout. Set both if you want sound to switch back. If HDMI audio is missing, open settings again with the TV layout active. Apps that select their own output may ignore Windows defaults.
- **HDR** can turn on, turn off or stay unchanged per layout. It applies to supported active screens. Older Windows color controls may also affect wide color.
- **Steam Big Picture** offers Off, Controller only and Every TV switch. Existing enabled settings upgrade to Controller only. This recognizes the built-in XInput shortcut. Steam Input mapped to a keyboard shortcut counts as keyboard input. Steam remains open on return.
- **Appearance** follows Windows app mode. On supported Windows 11 builds, enable Windows transparency effects and reopen settings for a frosted background.

## TV compatibility

Windows display switching works through the graphics driver. You can use it with a screen Windows detects and select the input yourself. **Automatic TV control currently targets TCL Google TVs only.**

| TV | Remote control status |
| --- | --- |
| TCL QM7K · Google TV · Wi-Fi · HDMI 1 | Wake and direct HDMI 1 selection confirmed on the original setup. |
| Other TCL QM and TCL Google TVs | Untested. Pairing, network standby and HDMI input identifiers can vary by model, region and firmware. |
| TCL Roku TV and Fire TV | Unsupported by this integration. |
| Samsung | Coming soon. No release date yet. |
| Other brands | Testing needed. |

### Pair a TCL Google TV

1. Connect the PC to **HDMI 1**. Put both devices on the same local network. On the tested QM7K, enable **Settings → System → Power & Energy → Energy modes → Network standby**.
2. With the TV awake, right-click the tray icon → **Google TV**. Click **Find TV** or enter its local IPv4 address. Check that you have the right TV.
3. Click **Pair**, enter the six characters shown on the TV and click **Confirm**. Pairing saves immediately. This pairing is separate from a phone remote.
4. Test **Connection**, then **Standby** and **Wake**. Wake starts the network wake attempt immediately. The TV can still take several seconds to respond.
5. From a different input, test **TCL HDMI 1**. Verify the TV actually selects the port. A no-signal screen is expected while Windows has the TV disconnected.
6. Choose **TCL app link (HDMI 1)**. Enable **Wake for TV mode** and **Select HDMI 1** as desired. Save. If the input command arrives too early, try a delay of 5–8 seconds.
7. Optionally enable **Sleep TV on return**. This sends standby after a successful switch from the saved TV layout to the desk. You can also toggle it from the tray menu.

**If direct selection fails**, try **Menu keys** while watching the TV. These are real remote presses. Start from a safe screen. For a row ordered Google TV Home → AirPlay → Antenna → HDMI 1, try the following sequence if F3 opens Sources and Left stops at the first tile.

```text
HOME F3 WAIT LEFT LEFT LEFT LEFT LEFT LEFT LEFT LEFT RIGHT RIGHT RIGHT OK
```

Try INPUT in place of F3 or adjust the number of RIGHT presses. WAIT pauses for 750 ms. The legacy HDMI key is also available. Leave input automation off if the result is inconsistent. DeskTV cannot verify the visible input.

## Recovery

- **Blank picture** — Check the input, then try your restore shortcut. During setup or if the tray is closed, use **Win + P → Extend**. Another option is **Win + R**, type `DisplaySwitch.exe /extend` and press Enter.
- **Device unavailable** — Turn the TV on and check the cable. After changing GPU ports, monitors or drivers, run **Display setup** again.
- **Timeout while asleep** — Verify Network standby, check the current IP and test Connection while awake. Guest Wi-Fi can isolate devices. Try entering the IP directly if discovery fails.
- **Controller records but does nothing** — Close the editor, release the buttons and hold the full combination past the configured time. Check the tray app is running.
- **Switch failed** — DeskTV attempts to restore the previous layout if the new displays fail to stabilize. Normal switches have no confirmation countdown. Check `%LOCALAPPDATA%\DeskPlusTV\LastSwitch.txt` for details.

## Privacy and removal

Profiles, preferences and logs live in `%LOCALAPPDATA%\DeskPlusTV`. Pairing credentials in `pair.bin` are protected with Windows DPAPI for the current user. The TV address and remote settings are in `television.json`. Keep this folder private. To forget a TV, exit DeskTV and remove those two files.

Exit DeskTV and uninstall through Windows **Installed apps**. Your data folder stays in place for reinstalls. Delete it manually only if you want to erase all profiles, backups and pairing data.

## Build from source

On Linux with Go 1.24.4 or newer, NSIS 3, zip and Bash installed, run from the repository root.

```bash
go install github.com/tc-hib/go-winres@v0.3.3
export PATH="$(go env GOPATH)/bin:$PATH"
bash build.sh
bash package.sh
```

The build runs logic tests and Windows vet checks before cross-compiling the x64 executables. The installer appears in `dist/`. For automation, DeskTV.exe accepts `setup`, `tray`, `toggle`, `desk`, `tv`, `settings`, `google`, `saveDesk` and `saveTV`. DeskTV is distributed under the MIT license (LICENSE). Third-party notices are in Licenses.txt.

**Testing another TV?** Open a compatibility issue with the exact model, region, firmware, connection type, HDMI port and results for pairing, wake, input selection and standby. Remove IP addresses, pairing codes and device IDs from screenshots or logs.
