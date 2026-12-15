package devices

import ()

type Device interface {
	Write(data string)
}

type Shutdowner interface {
	Shutdown()
}
