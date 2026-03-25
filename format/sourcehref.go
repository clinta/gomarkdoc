package format

import (
	"fmt"
	"path/filepath"

	"github.com/princjef/gomarkdoc/lang"
)

func locationAnchor(loc lang.Location) string {
	if loc.Start.Line == loc.End.Line {
		return fmt.Sprintf("L%d", loc.Start.Line)
	}

	return fmt.Sprintf("L%d-L%d", loc.Start.Line, loc.End.Line)
}

func sourcePathFromWorkDir(loc lang.Location) (string, error) {
	if filepath.IsAbs(loc.Filepath) {
		relative, err := filepath.Rel(loc.WorkDir, loc.Filepath)
		if err != nil {
			return "", err
		}

		return relative, nil
	}

	return loc.Filepath, nil
}

func sourcePathFromRepoRoot(loc lang.Location) (string, error) {
	relative, err := sourcePathFromWorkDir(loc)
	if err != nil {
		return "", err
	}

	full := filepath.Join(loc.Repo.PathFromRoot, relative)
	p, err := filepath.Rel(string(filepath.Separator), full)
	if err != nil {
		return "", err
	}

	return p, nil
}

func relativeSourceHref(loc lang.Location) (string, bool, error) {
	if loc.OutputFile == "" {
		return "", false, nil
	}

	sourcePath := loc.Filepath
	if !filepath.IsAbs(sourcePath) {
		sourcePath = filepath.Join(loc.WorkDir, sourcePath)
	}

	outputPath := loc.OutputFile
	if !filepath.IsAbs(outputPath) {
		outputPath = filepath.Join(loc.WorkDir, outputPath)
	}

	rel, err := filepath.Rel(filepath.Dir(outputPath), sourcePath)
	if err != nil {
		return "", false, err
	}

	return fmt.Sprintf("%s#%s", filepath.ToSlash(rel), locationAnchor(loc)), true, nil
}
