## Hardware Monitoring Integration - UHWMON

Display OpenLinkHub device temperatures and fan / pump speeds in `lm-sensors` and KDE System Monitor.

### Install UHWMON

Install [UHWMON](https://github.com/jurkovic-nikola/uhwmon) using the DKMS installation instructions.

### Load UHWMON

```bash
sudo modprobe uhwmon
echo 'uhwmon' | sudo tee /etc/modules-load.d/uhwmon.conf > /dev/null
```

### Setup udev rules

Create a dedicated hardware monitoring integration rules file:

```bash
echo 'SUBSYSTEM=="misc", KERNEL=="uhwmon", MODE:="0660", GROUP:="openlinkhub"' | sudo tee /etc/udev/rules.d/99-openlinkhub-uhwmon.rules > /dev/null
```

### Reload udev rules

```bash
sudo udevadm control --reload-rules
sudo udevadm trigger --action=add --subsystem-match=misc --sysname-match=uhwmon
sudo udevadm settle
ls -l /dev/uhwmon
```

The device should belong to `root openlinkhub` with permissions `crw-rw----`.

### Configure OpenLinkHub (config.json)

Set `enableHwmon` to `true` in your existing `config.json`.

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

### Verify sensors

```bash
sensors | awk '/^openlinkhub_/{show=1} show; /^$/{show=0}'
```

Device sensors should now be available in `lm-sensors` and KDE System Monitor.
