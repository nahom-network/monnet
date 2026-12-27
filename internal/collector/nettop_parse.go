package collector

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/nahom-network/netpulse/internal/model"
)

// parseNettopCSV parses the CSV stream produced by
//
//	nettop -P -d -L 0 -x -n -t external -J bytes_in,bytes_out
//
// Each block starts with a header containing bytes_in/bytes_out and is followed
// by rows of "process.pid,bytes_in,bytes_out". In delta mode each block reports
// the bytes moved during the previous sample interval. The first block is
// historically noisy (it can contain totals accrued before nettop attached), so
// callers can skip it with skipFirstSample.
func parseNettopCSV(r io.Reader, emit EmitFunc, skipFirstSample bool) error {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	cr.LazyQuotes = true

	inIdx, outIdx := -1, -1
	seenHeader := false
	skipBlock := false
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read nettop output: %w", err)
		}
		if len(rec) == 0 {
			continue
		}
		first := strings.TrimSpace(rec[0])
		if idxIn, idxOut, ok := nettopHeader(rec); ok {
			inIdx, outIdx = idxIn, idxOut
			if !seenHeader {
				seenHeader = true
				skipBlock = skipFirstSample
			} else {
				skipBlock = false
			}
			continue
		}
		if skipBlock || !seenHeader || first == "" {
			continue
		}
		if inIdx < 0 || outIdx < 0 || inIdx >= len(rec) || outIdx >= len(rec) {
			continue
		}
		dot := strings.LastIndexByte(first, '.')
		if dot <= 0 || dot == len(first)-1 {
			continue
		}
		pid64, err := strconv.ParseInt(first[dot+1:], 10, 32)
		if err != nil || pid64 < 0 {
			continue
		}
		rx := parseNettopBytes(rec[inIdx])
		tx := parseNettopBytes(rec[outIdx])
		if rx == 0 && tx == 0 {
			continue
		}
		if emit != nil {
			emit([]model.Delta{{PID: int32(pid64), RxBytes: rx, TxBytes: tx}})
		}
	}
}

func nettopHeader(rec []string) (inIdx, outIdx int, ok bool) {
	inIdx, outIdx = -1, -1
	for i, cell := range rec {
		switch strings.TrimSpace(strings.ToLower(cell)) {
		case "bytes_in":
			inIdx = i
		case "bytes_out":
			outIdx = i
		}
	}
	return inIdx, outIdx, inIdx >= 0 && outIdx >= 0
}

func parseNettopBytes(s string) int64 {
	s = strings.TrimSpace(strings.Trim(s, `"`))
	if s == "" {
		return 0
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		if n < 0 {
			return 0
		}
		return n
	}
	// -x should produce raw integers, but tolerate a human-readable suffix if
	// a future macOS version ignores it.
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return 0
	}
	f, err := strconv.ParseFloat(fields[0], 64)
	if err != nil || f < 0 {
		return 0
	}
	if len(fields) > 1 {
		switch strings.ToLower(fields[1]) {
		case "kb":
			f *= 1_000
		case "mb":
			f *= 1_000_000
		case "gb":
			f *= 1_000_000_000
		case "kib":
			f *= 1024
		case "mib":
			f *= 1024 * 1024
		case "gib":
			f *= 1024 * 1024 * 1024
		}
	}
	return int64(f)
}
