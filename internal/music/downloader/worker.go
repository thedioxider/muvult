package downloader

type Worker interface {
	Create() error
	Close() error
}
