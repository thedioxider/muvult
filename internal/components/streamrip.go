package components

import (
	"log"

	"dev.diomentia.space/muvult/integrations/streamrip"
)

func init() {
	Streamrip = Executable{data: streamrip.Streamrip}
	err := Streamrip.init()
	if err != nil {
		log.Fatal(err)
	}
}
