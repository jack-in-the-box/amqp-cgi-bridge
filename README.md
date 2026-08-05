# AMQP FastCGI bridge

AMQP FastCGI bridge is an AMQP consumer which consumes messages from AMQP server and process them using FastCGI server.
It was built to address problems of consuming AMQP messages with PHP. [More information](https://medium.com/@sergey.kolodyazhnyy/consuming-amqp-messages-in-php-6650c06936fa).

## Install

You can download binary from [GitHub release page](https://github.com/skolodyazhnyy/amqp-cgi-bridge/releases), or using go get:

```
go get github.com/skolodyazhnyy/amqp-cgi-bridge
```

## Usage

Application requires simple YAML configuration file which contains AMQP URL and list of queues to consume messages.

### Command line options

```
amqp-cgi-bridge [options] [config.yml]

Options:
  -config string
        Configuration file (default "config.yml")
  -log string
        Log format: json or text (default "text")
  -loglevel string
        Log level: debug, info or error (default "info")
  -v    Print version
```

### Configuration file

```yaml
# AMQP URI (see https://www.rabbitmq.com/uri-spec.html)
amqp_url: "amqp://localhost"

# an array of consumers
consumers:
  - # a queue to consume messages
    queue: "messages"
    # address of FastCGI server and name of the script to run to process messages
    fastcgi:
      net: "tcp"
      addr: "127.0.0.1:9000"
      script_name: "/path/to/script.php"
    # number of messages to be processed in parallel
    parallelism: 10
    # prefetch value for consumer (if not specified, same as parallelism)
    prefetch: 10
    # additional environment variables
    env:
      QUEUE_NAME: "messages"

  - # a consumer on another vhost, with its own connection
    queue: "notifications"
    amqp_url: "amqp://localhost/other-vhost"
    fastcgi:
      net: "tcp"
      addr: "127.0.0.1:9000"
      script_name: "/path/to/script.php"
```

Each consumer may override `amqp_url` with its own value. Consumers sharing a URL share a single connection;
consumers with different URLs get one connection each, which is how a single bridge process can consume queues
from several vhosts. Without a per-consumer `amqp_url`, the root value is used.

Then, you need to configure and start PHP-FPM server (or any other FastCGI server) to process messages.

Your PHP script to process messages will work more or less same way as with Web Server, message body will be delivered
in request body, and AMQP headers will be available through `$_SERVER` variable.

