package ext_NNNN_indexer

import (
	"encoding/json/jsontext"
	"io"
	"io/fs"
	"net/url"

	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	extensiontypes "github.com/ocfl-archive/gocfl/gocfl-core/v3/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v3/pkg/ocfllogger"
)

const LoggingIndexerName = "NNNN-indexer-logging-object"

type LoggingIndexerConfig struct {
	*extensiontypes.Config
}

type LoggingIndexer struct {
	*LoggingIndexerConfig
	metadata map[string]any
	logger   ocfllogger.OCFLLogger
}

func (li *LoggingIndexer) WithLogger(logger ocfllogger.OCFLLogger) extensiontypes.Extension {
	li.logger = logger.With("extension", LoggingIndexerName)
	return li
}

func (li *LoggingIndexer) Load(jsontext.Value, fs.FS) error {
	// no config file currently defined; placeholder to satisfy interface
	return nil
}

func (li *LoggingIndexer) Terminate() error {
	return nil
}

func (li *LoggingIndexer) GetConfig() any {
	//TODO implement me
	panic("implement me")
}

func (li *LoggingIndexer) IsRegistered() bool {
	return false
}

func (li *LoggingIndexer) SetParams(map[string]string) error {
	//TODO implement me
	panic("implement me")
}

func (li *LoggingIndexer) WriteConfig(appendfs.FS) error {
	//TODO implement me
	panic("implement me")
}

func NewLoggingIndexer() (*LoggingIndexer, error) {
	config := &LoggingIndexerConfig{Config: &extensiontypes.Config{ExtensionName: LoggingIndexerName}}
	li := &LoggingIndexer{LoggingIndexerConfig: config, metadata: map[string]any{}}
	return li, nil
}

func (li *LoggingIndexer) GetName() string {
	return LoggingIndexerName
}

func (li *LoggingIndexer) GetDescription() string { return "Logging Indexer" }
func (li *LoggingIndexer) Start() error {
	li.metadata = map[string]any{}
	return nil
}
func (li *LoggingIndexer) AddFile(_ url.URL) error {
	return nil
}

func (li *LoggingIndexer) MoveFile(_ url.URL) error {
	return nil

}

func (li *LoggingIndexer) DeleteFile(_ url.URL) error {
	return nil

}

func (li *LoggingIndexer) WriteLog(_ io.Writer) error {
	return nil

}

var (
	_ extensiontypes.Extension = &LoggingIndexer{}
	_                          = NewLoggingIndexer
)
