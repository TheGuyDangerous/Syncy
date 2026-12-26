package core

func (f Folder) Sends() bool {
	return !f.Paused && (f.Direction == SendReceive || f.Direction == SendOnly)
}

func (f Folder) Receives() bool {
	return !f.Paused && (f.Direction == SendReceive || f.Direction == ReceiveOnly)
}
