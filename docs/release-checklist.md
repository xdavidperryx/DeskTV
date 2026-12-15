# Preview release checklist

- Confirm the project license and review third-party notices. Keep personal profiles and TV credentials out of version control.
- Run the GitHub build and Windows installation checks. Use the installer and matching checksum from the same build.
- On a clean Windows account, test startup and desktop options. Check that the wizard opens on Finish. Cancel mid-setup and verify that saved profiles are unchanged.
- Try selecting a desk screen as the TV and confirm that setup rejects it. Test all three desk screens, then just the TV, then Finish. Check display placement, refresh rates, mixed DPI and the tray icon.
- Test both directions with the tray, Start menu, keyboard and controller. Verify recovery with the TV unavailable. Check audio, HDR and Steam independently.
- On a paired QM7K, test a cold wake from network standby, HDMI 1 and return to desk with standby enabled. Confirm that disabling TV automation leaves the TV alone.
- Upgrade with the tray running, exit when prompted and retry. Check saved profiles, pairing, hotkeys and optional shortcuts. Test uninstall.
- Document any untested combinations. Attach the installer and its checksum to a GitHub pre-release only after review. Regenerate checksums after any code signing.
