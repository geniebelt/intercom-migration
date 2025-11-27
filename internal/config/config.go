package config
package config

import (
	"flag"
	"log"
















}	}		log.Fatal("Please provide both -source and -dest tokens")	if SourceToken == "" || DestToken == "" {	flag.Parse()	flag.StringVar(&DestToken, "dest", "", "Destination Intercom Token")	flag.StringVar(&SourceToken, "source", "", "Source Intercom Token")func ParseFlags() {)	DestToken   string	SourceToken stringvar ()