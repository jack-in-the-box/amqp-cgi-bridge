package main

import (
	"context"
	"flag"
	"fmt"
	"io/ioutil"
	"os"
	"os/signal"
	"time"

	"github.com/jack-in-the-box/amqp-cgi-bridge/bridge"
	"github.com/skolodyazhnyy/go-common/log"
	"gopkg.in/yaml.v2"
)

var version = "unknown"
var commit = "unknown"

var config struct {
	AMQPURL   string `yaml:"amqp_url"`
	Consumers []struct {
		Queue          string
		AMQPURL        string `yaml:"amqp_url"`
		Prefetch       *int
		Parallelism    int
		FailureTimeout time.Duration
		Env            map[string]string
		FastCGI        struct {
			Net        string
			Addr       string
			ScriptName string `yaml:"script_name"`
		}
	}
}

func load(filename string, v interface{}) error {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return err
	}

	return yaml.Unmarshal(data, v)
}

func main() {
	// parse flags
	filename := flag.String("config", "config.yml", "Configuration")
	logfmt := flag.String("log", "text", "Log format: json or text")
	loglevel := flag.String("loglevel", "info", "Log level: debug, info or error")
	printVersion := flag.Bool("v", false, "Print version")
	flag.Parse()

	if *printVersion {
		fmt.Println("Version", version)
		fmt.Println("Commit", commit)
		os.Exit(0)
	}

	logger := log.New(*logfmt, os.Stdout, log.DefaultTextFormat).With(log.R{
		"app":     "amqp-cgi-bridge",
		"version": version,
	})

	// Parse log level and create leveled logger
	level := bridge.ParseLogLevel(*loglevel)

	if err := load(*filename, &config); err != nil {
		logger.Fatal(err)
	}

	ctx := context.Background()
	var targets []bridge.ConsumerTarget

	for _, c := range config.Consumers {
		if c.FastCGI.Net == "" {
			c.FastCGI.Net = "tcp"
		}

		if c.FastCGI.Addr == "" {
			c.FastCGI.Addr = "127.0.0.1:9000"
		}

		if c.FastCGI.ScriptName == "" {
			c.FastCGI.ScriptName = "index.php"
		}

		p := bridge.NewFastCGIProcessor(
			c.FastCGI.Net,
			c.FastCGI.Addr,
			c.FastCGI.ScriptName,
			bridge.NewLeveledLogger(logger.Channel("fastcgi").With(log.R{
				"script_name": c.FastCGI.ScriptName,
			}), level),
		)

		if c.Env != nil {
			p = bridge.ProcessorWithEnv(p, c.Env)
		}

		if c.Parallelism <= 0 {
			c.Parallelism = 1
		}

		if c.Prefetch == nil {
			c.Prefetch = &c.Parallelism
		}

		if c.FailureTimeout == 0 {
			c.FailureTimeout = 10 * time.Second
		}

		amqpURL := c.AMQPURL
		if amqpURL == "" {
			amqpURL = config.AMQPURL
		}

		targets = append(targets, bridge.ConsumerTarget{
			URL: amqpURL,
			Queue: bridge.Queue{
				Name:           c.Queue,
				Prefetch:       *c.Prefetch,
				Parallelism:    c.Parallelism,
				FailureTimeout: c.FailureTimeout,
				Processor:      p,
			},
		})
	}

	groups := bridge.GroupByURL(targets)
	consumers := make([]*bridge.AMQPConsumer, 0, len(groups))

	for _, group := range groups {
		groupLogger := logger.Channel("amqp").With(log.R{"vhost": bridge.VhostOf(group.URL)})
		consumers = append(consumers, bridge.NewAMQPConsumer(ctx, group.URL, group.Queues, bridge.NewLeveledLogger(groupLogger, level)))
	}

	signals := make(chan os.Signal)
	signal.Notify(signals, os.Interrupt, os.Kill)

	s := <-signals
	logger.Infof("Signal %v received, stopping...", s)

	for _, consumer := range consumers {
		consumer.Stop()
	}
}
