package testutils

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var oldRmDataDir func() error

type DataFileFixture struct {
	*Fixture
	wd              string
	dataFileTempDir string
	rmDataFileDir   func() error
}

func NewDataFileFixture(t *testing.T) (f *DataFileFixture) {
	if oldRmDataDir != nil {
		// don't use wbgong.Warn here to avoid unneeded test failures
		log.Printf("SetupTempDir(): WARNING: using auto cleanup for previous NewDataFileFixture() " +
			"[perhaps due to an unfinished fixture setup]")
		// the previous test may have completed already, so it must not be failed here
		if err := oldRmDataDir(); err != nil {
			log.Printf("SetupTempDir(): WARNING: auto cleanup failed: %v", err)
		}
	}
	f = &DataFileFixture{Fixture: NewFixture(t)}
	var err error
	f.wd, err = os.Getwd()
	f.Ckf("Getwd", err)
	f.dataFileTempDir, f.rmDataFileDir = setupTempDir(f.T())
	oldRmDataDir = f.rmDataFileDir
	return
}

func (f *DataFileFixture) TearDownDataFiles() {
	oldRmDataDir = nil
	rmErr := f.rmDataFileDir()
	cdErr := os.Chdir(f.wd)
	f.Ckf("rmDataFileDir()", rmErr)
	f.Ckf("Chdir", cdErr)
}

func (f *DataFileFixture) SourceDir() string {
	return f.wd
}

func (f *DataFileFixture) DataFileTempDir() string {
	return f.dataFileTempDir
}

func (f *DataFileFixture) DataFilePath(dataFile string) string {
	return filepath.Join(f.dataFileTempDir, dataFile)
}

func (f *DataFileFixture) ensureTargetDirs(targetName string) (targetPath string) {
	targetPath = f.DataFilePath(targetName)
	if strings.Contains(targetName, "/") {
		// the target file is under a subdir
		f.Ckf("MkdirAll", os.MkdirAll(filepath.Dir(targetPath), 0o750))
	}
	return
}

func (f *DataFileFixture) readSourceDataFile(sourceName string) []byte {
	data, err := os.ReadFile(filepath.Join(f.wd, sourceName)) //nolint:gosec // test fixture reads caller-specified data files
	f.Ckf("ReadFile()", err)
	return data
}

func (f *DataFileFixture) ReadSourceDataFile(sourceName string) string {
	return string(f.readSourceDataFile(sourceName))
}

func (f *DataFileFixture) CopyModifiedDataFileToTempDir(sourceName, targetName string, edit func(string) string) (targetPath string) {
	data := string(f.readSourceDataFile(sourceName))
	targetPath = f.ensureTargetDirs(targetName)
	f.Ckf("WriteFile", os.WriteFile(targetPath, []byte(edit(data)), 0o600))
	return
}

func (f *DataFileFixture) CopyDataFileToTempDir(sourceName, targetName string) (targetPath string) {
	data := f.readSourceDataFile(sourceName)
	targetPath = f.ensureTargetDirs(targetName)
	f.Ckf("WriteFile", os.WriteFile(targetPath, data, 0o600))
	return
}

func (f *DataFileFixture) CopyDataFilesToTempDir(names ...string) {
	for _, name := range names {
		srcName, dstName, found := strings.Cut(name, ":")
		if !found {
			dstName = name
		}
		f.CopyDataFileToTempDir(srcName, dstName)
	}
}

func (f *DataFileFixture) WriteDataFile(filename, content string) string {
	targetPath := f.ensureTargetDirs(filename)
	f.Ckf("WriteFile()", os.WriteFile(targetPath, []byte(content), 0o600))
	return targetPath
}

func (f *DataFileFixture) RmFile(filename string) {
	f.Ckf("Remove()", os.Remove(f.DataFilePath(filename)))
}

func (f *DataFileFixture) Touch(filename string, time time.Time) {
	targetPath := f.ensureTargetDirs(filename)
	f.Ckf("Chtimes()", os.Chtimes(targetPath, time, time))
}
