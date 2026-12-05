## Battery Integration - UHID

Display OpenLinkHub device batteries in your desktop's power settings.

### Load UHID

```bash
sudo modprobe uhid
echo 'uhid' | sudo tee /etc/modules-load.d/openlinkhub-battery.conf > /dev/null
```

### Setup udev rules

Create a dedicated battery integration rules file:

```bash
echo 'SUBSYSTEM=="misc", KERNEL=="uhid", MODE="0660", GROUP="openlinkhub", OPTIONS+="static_node=uhid"' | sudo tee /etc/udev/rules.d/99-openlinkhub-uhid.rules > /dev/null
echo 'SUBSYSTEM=="input", KERNEL=="input[0-9]*", ATTR{phys}=="openlinkhub/battery/headset/*", ENV{SOUND_INITIALIZED}="1", ENV{SOUND_FORM_FACTOR}="headset"' | sudo tee -a /etc/udev/rules.d/99-openlinkhub-uhid.rules > /dev/null
```

### Reload udev rules

```bash
sudo udevadm control --reload-rules
sudo udevadm trigger --action=add --subsystem-match=misc --sysname-match=uhid
sudo udevadm settle
ls -l /dev/uhid
```

The device should belong to `root openlinkhub` with permissions `crw-rw----`.

### Configure OpenLinkHub (config.json)

Set `enableBatteryIntegration` to `true` in your existing `config.json`.

- Standard system installation: `/opt/OpenLinkHub/config.json`.
- User installation: `config.json` in the OpenLinkHub working directory configured by your user service.

### Restart OpenLinkHub

For a system service:

```bash
sudo systemctl restart OpenLinkHub.service
```

For a user service:

```bash
systemctl --user restart OpenLinkHub.service
```

Connected devices should now appear in your desktop's battery list.
