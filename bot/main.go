package main

import (
	"fmt"
	"log"
	"time"

	"golang.org/x/crypto/ssh"
)

const (
	flag     = "SSL_CTF{shp10n1r0_g0lub1r0_15_th3_b35t_it4l14n_br41nr0t}"
	password = "c56af749-a137-4192-af2d-def2fe33cb0b"
	username = "user"
	address  = "golubiro_task:2222"
)

func main() {
	config := &ssh.ClientConfig{
		User: username,
		Auth: []ssh.AuthMethod{
			ssh.Password(password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	var client *ssh.Client
	var err error
	for {
		client, err = ssh.Dial("tcp", address, config)
		if err == nil {
			defer client.Close()
			break
		}
		log.Println(err)
		time.Sleep(5 * time.Second)
	}

	session, err := client.NewSession()
	if err != nil {
		log.Fatal(err)
	}
	defer session.Close()

	modes := ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}

	if err := session.RequestPty("xterm", 80, 40, modes); err != nil {
		log.Fatal(err)
	}

	stdin, err := session.StdinPipe()
	if err != nil {
		log.Fatal(err)
	}

	stdout, err := session.StdoutPipe()
	if err != nil {
		log.Fatal(err)
	}

	go func() {
		buf := make([]byte, 1024)
		for {
			n, err := stdout.Read(buf)
			if err != nil {
				return
			}
			fmt.Print(string(buf[:n]))
		}
	}()

	if err := session.Shell(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("connection success")
	for {
		log.Println("printing flag...")
		stdin.Write([]byte(flag))
		time.Sleep(5 * time.Second)
	}

	session.Wait()
}
