package main

import (
	"fmt"
	"log"
	"slices"

	"golang.org/x/crypto/ssh"
)

const (
	username = "user"
	password = "c56af749-a137-4192-af2d-def2fe33cb0b"
)

var flagPrefix = []byte{'S', 'S', 'L', '_', 'C', 'T', 'F', '{'}

func main() {
	config := &ssh.ClientConfig{
		User: username,
		Auth: []ssh.AuthMethod{
			ssh.Password(password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	client, err := ssh.Dial("tcp", "127.0.0.1:2222", config)
	if err != nil {
		log.Fatal("dial error: ", err)
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		log.Fatal("session error: ", err)
	}
	defer session.Close()

	output, _ := session.CombinedOutput("timeout 5 cat /dev/pts/0")
	fmt.Printf("output: %s\n", output)

	founded := false
	for secs := uint8(0); secs < 60; secs++ {
		data := make([]byte, 8)
		copy(data, output)
		modifDecrypt(data, secs)
		if slices.Equal(data, flagPrefix) {
			fmt.Printf("flag: %s", string(data))
			ost := make([]byte, len(output)-8)
			copy(ost, output[8:])
			modifDecrypt(ost, secs)
			fmt.Printf("%s\n", string(ost))
			founded = true
		}
	}

	if !founded {
		fmt.Println("flag not decrypted")
	}
}
