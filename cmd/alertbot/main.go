package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/smeets/alertbot/channels"
	"github.com/smeets/alertbot/triggers"
)

func main() {
	configPath := flag.String("config", "alertbot.toml", "path to TOML config file")
	flag.Parse()

	cfg, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("alertbot: %v", err)
	}

	chs := buildChannels(cfg)
	if len(chs) == 0 {
		log.Fatal("alertbot: no delivery channels enabled")
	}

	rules, err := buildRules(cfg)
	if err != nil {
		log.Fatalf("alertbot: %v", err)
	}

	prettyPrint(os.Stdout, cfg, rules, time.Now())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	runner := cron.New(cron.WithLogger(cron.DefaultLogger))
	nameFromEntry := map[cron.EntryID]string{}
	entryFromName := map[string]cron.EntryID{}
	for name, rule := range rules {
		eid := runner.Schedule(rule,
			cron.FuncJob(func() {
				r := runner.Entry(entryFromName[name])
				log.Printf("running: job=%s, next=%s\n", name, r.Next)
				fire(ctx, name, rule, chs)
			}))
		nameFromEntry[eid] = name
		entryFromName[name] = eid
	}
	runner.Start()

	log.Printf("started: pid=%d", os.Getpid())
	<-ctx.Done()
	log.Println("shutting down")
	<-runner.Stop().Done()
}

// fire executes a rule and delivers an alert if the result indicates a
// problem.
func fire(ctx context.Context, name string, r triggers.Rule, chs []channels.Channel) {
	res, err := r.Fire(ctx)
	if err != nil {
		log.Printf("alertbot: trigger %q error: %v", name, err)
		return
	}
	if !res.Problem {
		return
	}
	a := channels.Alert{
		TriggerName: name,
		Message:     res.Message,
		At:          time.Now(),
	}
	for _, ch := range chs {
		if err := ch.Deliver(ctx, a); err != nil {
			log.Printf("alertbot: deliver via %T: %v", ch, err)
		}
	}
}
