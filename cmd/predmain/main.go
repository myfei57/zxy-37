// Command predmain starts the industrial equipment predictive maintenance
// platform with a demo dataset so every control page has content.
package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"predmain/internal/alert"
	"predmain/internal/audit"
	"predmain/internal/console"
	"predmain/internal/device"
	"predmain/internal/feature"
	"predmain/internal/model"
	"predmain/internal/ns"
	"predmain/internal/plan"
	"predmain/internal/quota"
	"predmain/internal/sensor"
	"predmain/internal/store"
	"predmain/internal/trend"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	dataDir := flag.String("data", "./data", "file persistence directory")
	flag.Parse()

	st, err := store.New(*dataDir)
	if err != nil {
		log.Fatalf("store: %v", err)
	}

	namespace := ns.NewManager()
	registry := ns.NewRegistry(namespace)
	line, err := namespace.Ensure("冲压车间", "一号产线")
	if err != nil {
		log.Fatalf("namespace: %v", err)
	}

	deviceMgr := device.NewManager(registry)
	sensorMgr := sensor.NewManager(deviceMgr, st)
	windowMgr := feature.NewWindowManager(sensorMgr)
	normalizer := feature.NewNormalizer()
	quotaMgr := quota.NewManager(st)
	quotaMgr.SetLimit(line.Scope(), 5000)
	extractor := feature.NewExtractor(windowMgr, normalizer, quotaMgr, st)
	aggregator := feature.NewAggregator(windowMgr)
	filter := trend.NewFilter(3)
	trendMgr := trend.NewManager(aggregator, filter, st)
	modelMgr := model.NewManager(st, trendMgr)
	if _, err := modelMgr.Publish("v1.0", []float64{0.6, 0.2}, 12); err != nil {
		log.Fatalf("publish model: %v", err)
	}
	alertEngine := alert.NewEngine(modelMgr, st)
	alertEngine.SetDevices(deviceMgr)
	advisor := plan.NewAdvisor(trendMgr, st)
	auditRecorder := audit.NewRecorder(st)

	deviceMgr.AttachHooks(device.Hooks{
		Windows:   windowMgr,
		Baselines: trendMgr,
		Alerts:    alertEngine,
	})

	motor, err := deviceMgr.Register("电机 M-01", line.ID)
	if err != nil {
		log.Fatalf("register device: %v", err)
	}
	pump, err := deviceMgr.Register("循环泵 P-02", line.ID)
	if err != nil {
		log.Fatalf("register device: %v", err)
	}
	for _, dev := range []device.Device{motor, pump} {
		quotaMgr.SetDeviceScope(dev.ID, line.Scope())
	}
	motorSensor, err := sensorMgr.Attach(motor.ID, 1)
	if err != nil {
		log.Fatalf("attach sensor: %v", err)
	}
	_ = deviceMgr.SetSensor(motor.ID, motorSensor.ID)
	pumpSensor, err := sensorMgr.Attach(pump.ID, 1)
	if err != nil {
		log.Fatalf("attach sensor: %v", err)
	}
	_ = deviceMgr.SetSensor(pump.ID, pumpSensor.ID)

	server := console.NewServer(
		namespace,
		registry,
		deviceMgr,
		sensorMgr,
		windowMgr,
		extractor,
		aggregator,
		modelMgr,
		trendMgr,
		filter,
		alertEngine,
		advisor,
		quotaMgr,
		auditRecorder,
		st,
	)

	if err := alertEngine.UpsertRule(alert.Rule{
		ID:          "vib-high",
		DeviceID:    motor.ID,
		Metric:      "rms",
		High:        60,
		Critical:    30,
		SuppressFor: time.Minute,
	}); err != nil {
		log.Fatalf("upsert rule: %v", err)
	}

	seedSampling(sensorMgr, motor.ID, 1)
	seedSampling(sensorMgr, pump.ID, 8)
	for _, dev := range []device.Device{motor, pump} {
		if _, err := server.RefreshDevice(dev.ID); err != nil {
			log.Printf("refresh %s: %v", dev.ID, err)
		}
	}

	log.Printf("predmain listening on %s (data=%s)", *addr, *dataDir)
	if err := server.Start(*addr); err != nil {
		log.Fatalf("server: %v", err)
	}
}

// seedSampling writes one sampling cycle of readings and runs the refresh
// pipeline so the console pages show live content.
func seedSampling(sensorMgr *sensor.Manager, deviceID string, base float64) {
	now := time.Now().UTC()
	for i := 0; i < 12; i++ {
		value := base + float64(i%4)
		if _, err := sensorMgr.Sample(deviceID, value, now.Add(time.Duration(i)*time.Second)); err != nil {
			log.Printf("sample %s: %v", deviceID, err)
			return
		}
	}
	if _, err := sensorMgr.CompleteCycle(deviceID); err != nil {
		log.Printf("complete cycle %s: %v", deviceID, err)
	}
	fmt.Printf("seeded sampling for %s\n", deviceID)
}
