package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"time"
)

type TelnetClient struct {
	host    string
	port    string
	timeout time.Duration
	conn    net.Conn
}

func NewTelnetClient(host, port string, timeout time.Duration) *TelnetClient {
	return &TelnetClient{
		host:    host,
		port:    port,
		timeout: timeout,
	}
}

func (t *TelnetClient) Connect() error {
	address := net.JoinHostPort(t.host, t.port)
	fmt.Fprintf(os.Stderr, "Connecting to %s...\n", address)

	conn, err := net.DialTimeout("tcp", address, t.timeout)
	if err != nil {
		return fmt.Errorf("connection failed: %v", err)
	}

	t.conn = conn
	fmt.Fprintf(os.Stderr, "Connected to %s\n", address)
	return nil
}

func (t *TelnetClient) Run() error {
	defer t.conn.Close()

	done := make(chan struct{})
	errChan := make(chan error, 2)

	go func() {
		if err := t.readFromServer(); err != nil {
			errChan <- fmt.Errorf("server read error: %v", err)
		}
		done <- struct{}{}
	}()

	go func() {
		if err := t.writeToServer(); err != nil {
			errChan <- fmt.Errorf("stdin read error: %v", err)
		}
		done <- struct{}{}
	}()

	select {
	case <-done:
	case err := <-errChan:
		if err != nil && err != io.EOF {
			return err
		}
	}

	return nil
}

func (t *TelnetClient) readFromServer() error {
	reader := bufio.NewReader(t.conn)
	buf := make([]byte, 4096)

	for {
		n, err := reader.Read(buf)
		if err != nil {
			if err == io.EOF {
				fmt.Fprintf(os.Stderr, "\nConnection closed by server\n")
				return nil
			}
			return err
		}

		if n > 0 {
			os.Stdout.Write(buf[:n])
		}
	}
}

func (t *TelnetClient) writeToServer() error {
	reader := bufio.NewReader(os.Stdin)

	for {
		data, err := reader.ReadBytes('\n')
		if err != nil {
			if err == io.EOF {
				fmt.Fprintf(os.Stderr, "\nCtrl+D pressed, closing connection\n")
				return nil
			}
			return err
		}

		_, err = t.conn.Write(data)
		if err != nil {
			return err
		}
	}
}

func main() {
	var timeout int

	flag.IntVar(&timeout, "timeout", 10, "connection timeout in seconds")
	flag.Parse()

	if flag.NArg() < 2 {
		fmt.Fprintf(os.Stderr, "Usage: telnet [OPTIONS] HOST PORT\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		os.Exit(1)
	}

	host := flag.Arg(0)
	port := flag.Arg(1)

	client := NewTelnetClient(host, port, time.Duration(timeout)*time.Second)

	if err := client.Connect(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := client.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
