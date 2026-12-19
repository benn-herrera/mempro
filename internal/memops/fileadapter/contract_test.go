package fileadapter_test

import (
	"testing"

	"mempro/internal/memops/backend"
	"mempro/internal/memops/fileadapter/fileadaptertest"
	"mempro/internal/memops/memopstest"
)

func TestPortContract(t *testing.T) {
	memopstest.Run(t, memopstest.Backend{
		Name:           backend.Git,
		CorruptArchive: fileadaptertest.CorruptArchivedBytes,
	})
}
