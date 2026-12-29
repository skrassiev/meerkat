package feed

import (
	"context"
	"os"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var testDataDir = func() string {
	_, err := os.Stat("testdata")
	if os.IsNotExist(err) {
		return "../testdata"
	}
	return "testdata"
}()

func Test001_tempParseBad(t *testing.T) {
	for _, v := range []string{"23452525", "", " ", "  ", "234525 25", "1 2 3 ", "23452525\nadasd", "23452525\n", "3 4  5 c=asdf", "1 2 3 a t=\nsdf sf 3 c=34", "1 2 3 c=32424\n 3 4 5 t=", "3 44 55 6 c=\nt=", "2 3 4 5 v=\nt="} {

		assert.Error(t, func() error {
			_, err := scanTemperatureReading(strings.NewReader(v))
			return err
		}())
	}
}

func Test002_tempParseGood(t *testing.T) {
	for _, v := range []string{"23452525\n3 t=234", "1 2 3 \n4 6   t=346", "1 2 3\ndf t=346", "1 2 \n3 4 5 t=-123144 "} {
		assert.NoError(t, func() error {
			_, err := scanTemperatureReading(strings.NewReader(v))
			return err
		}())
	}
}

func TestSensorDevicePath(t *testing.T) {
	t.Setenv("W1_DEVICE_PATH", "")
	t.Setenv("W1_DEVICE_NAME", "")
	assert.Equal(t, "/sys/bus/w1/devices/28-3c01d607ca0a/w1_slave", sensorDevicePath())

	t.Setenv("W1_DEVICE_NAME", "28-other")
	assert.Equal(t, "/sys/bus/w1/devices/28-other/w1_slave", sensorDevicePath())

	sensor := path.Join(testDataDir, "temp_sensor_readings", "28_8c")
	t.Setenv("W1_DEVICE_PATH", sensor)
	if !assert.Equal(t, sensor, sensorDevicePath()) {
		return
	}
	v, err := getTemperatureReading(sensorDevicePath())
	assert.NoError(t, err)
	assert.Equal(t, int32(28812), v)
}

func Test003_tempParseFile(t *testing.T) {
	t.Setenv("W1_DEVICE_PATH", "")
	t.Setenv("W1_DEVICE_NAME", "")
	v, err := getTemperatureReading(testDataDir + sensorDevicePath())
	assert.NoError(t, err)
	assert.Equal(t, int32(29812), v)

}

func Test004_tempParseFilePersistent(t *testing.T) {
	t.Setenv("W1_DEVICE_PATH", "")
	t.Setenv("W1_DEVICE_NAME", "")
	ctx := context.Background()

	v, ts, err := getTemperatureReadingWithRetries(ctx, testDataDir+sensorDevicePath(), 11)
	assert.NoError(t, err)
	assert.LessOrEqual(t, time.Now().Sub(ts).Seconds(), 5.0)
	assert.Equal(t, int32(29812), v)

	v, _, err = getTemperatureReadingWithRetries(ctx, testDataDir+sensorDevicePath(), 1000)
	assert.NoError(t, err)
	assert.Equal(t, int32(29812), v)

	lastTime = time.Now().Add(-minRereshInterval)
	v, _, err = getTemperatureReadingWithRetries(ctx, testDataDir+sensorDevicePath(), -1)
	assert.NoError(t, err)
	assert.Equal(t, int32(29812), v)

	lastTime = time.Now().Add(-minRereshInterval)
	lastTemp = errTemp
	v, _, err = getTemperatureReadingWithRetries(ctx, testDataDir+sensorDevicePath(), 0)
	assert.NoError(t, err)
	assert.Equal(t, int32(29812), v)
}

func Test005_tempMonitorChanges(t *testing.T) {

	const (
		datapath = "temp_sensor_readings/"
		t88      = "28_8c"
		t95      = "29_5c"
		t98      = "29_8c"
		tr28     = "32_8c"
		m108     = "minus_10_8_c"
		m104     = "minus_10_4_c"
	)

	var noDelayCtx = func() context.Context {
		return context.WithValue(context.Background(), sensorMinReadingIntervalPathKey, time.Duration(0))
	}

	t.Setenv("W1_DEVICE_PATH", path.Join(testDataDir, datapath, t98))
	ctx := noDelayCtx()
	assert.True(t, strings.HasPrefix(TemperatureMonitor(ctx), "29.8"))

	ctx = context.WithValue(noDelayCtx(), sensorDevicePathKey, path.Join(testDataDir, datapath, t95))
	assert.Empty(t, TemperatureMonitor(ctx))

	ctx = context.WithValue(noDelayCtx(), sensorDevicePathKey, path.Join(testDataDir, datapath, t88))
	assert.True(t, strings.HasPrefix(TemperatureMonitor(ctx), "28.8"))

	ctx = context.WithValue(noDelayCtx(), sensorDevicePathKey, path.Join(testDataDir, datapath, tr28))
	assert.True(t, strings.HasPrefix(TemperatureMonitor(ctx), "32.8"))

	ctx = context.WithValue(noDelayCtx(), sensorDevicePathKey, path.Join(testDataDir, datapath, m108))
	assert.True(t, strings.HasPrefix(TemperatureMonitor(ctx), "-10.8"))

	ctx = context.WithValue(noDelayCtx(), sensorDevicePathKey, path.Join(testDataDir, datapath, m104))
	assert.Empty(t, TemperatureMonitor(ctx))
}
