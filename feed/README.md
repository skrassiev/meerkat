# Temperature sensor

Set `W1_DEVICE_NAME` to the sensor ID under `/sys/bus/w1/devices`.
For a different mount point, set `W1_DEVICE_PATH` to the complete readings
file path, for example `/mnt/sensors/28-3c01d607ca0a/w1_slave`.
A non-empty `W1_DEVICE_PATH` takes precedence over `W1_DEVICE_NAME`.
Leave both unset to use the default sensor.

# Testing

## Test successful public IP

```bash
TEST_PUBLIC_IP=$(curl ifconfig.io) go test -v ./...
```


## Block remote service on linux

To test failing remote service, such as api.ipify.org, block all IPs of that FQDN with:

```bash
sudo iptables -t filter -A OUTPUT -p tcp -d 104.21.192.0/24 -j DROP
go test -v
sudo iptables -t filter -F OUTPUT
go test -v
```

