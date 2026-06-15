package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/uzzal408/generateReportApp/internal/config"
	"github.com/uzzal408/generateReportApp/internal/database"
	"github.com/uzzal408/generateReportApp/internal/excel"
	"github.com/uzzal408/generateReportApp/internal/repository"
	"github.com/uzzal408/generateReportApp/internal/service"
	"github.com/uzzal408/generateReportApp/internal/worker"
)

func main() {
	cfgPath := flag.String("config", "config/config.yaml", "path to config file")
	flag.Parse()

	log.SetFlags(log.LstdFlags | log.Lshortfile)

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("[FATAL] load config: %v", err)
	}

	reportDB, err := database.New(cfg.ReportDB)
	if err != nil {
		log.Fatalf("[FATAL] connect report_db: %v", err)
	}
	defer reportDB.Close()

	outboxDB, err := database.New(cfg.OutboxDB)
	if err != nil {
		log.Fatalf("[FATAL] connect outbox_db: %v", err)
	}
	defer outboxDB.Close()

	reportRepo := repository.NewReportRequestRepo(reportDB)
	outboxRepo := repository.NewOutboxRepo(outboxDB)
	excelWriter := excel.NewWriter(cfg.Report.OutputPath)

	svc := service.New(reportRepo, outboxRepo, excelWriter, cfg.Report.ChunkSize)

	pollInterval := time.Duration(cfg.Report.PollIntervalSeconds) * time.Second
	stuckTimeout := time.Duration(cfg.Report.StuckTimeoutMinutes) * time.Minute

	w := worker.New(svc, pollInterval, stuckTimeout)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go w.Start()

	<-stop
	log.Println("[INFO] shutting down gracefully")
}
