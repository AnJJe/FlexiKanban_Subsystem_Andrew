package app

import (
 "encoding/json"
 "strings"
 "testing"
)

func TestBoardInternalNormalizeColumnGroupKey(t *testing.T) {
 t.Parallel()

 got, err := normalizeColumnGroupKey(nil)
 if err != nil {
 t.Fatalf("input=nil expected.error=nil actual.error=%v", err)
 }
 if got != defaultColumnGroupKey {
 t.Fatalf("input=nil expected.key=%s actual.key=%s", defaultColumnGroupKey, got)
 }

 customPtr := new(string)
 *customPtr = " sprint-1 "
 got, err = normalizeColumnGroupKey(customPtr)
 if err != nil {
 t.Fatalf("input=custom expected.error=nil actual.error=%v", err)
 }
 if got != "sprint-1" {
 t.Fatalf("expected.key=sprint-1 actual.key=%s", got)
 }

 tooLong := strings.Repeat("x", maxColumnGroupKeyLen+1)
 tooLongPtr := new(string)
 *tooLongPtr = tooLong
 if _, err := normalizeColumnGroupKey(tooLongPtr); err == nil {
 t.Fatalf("input.len=%d expected.error actual.error=nil", len(tooLong))
 }
}

func TestBoardInternalValidateColumnColor(t *testing.T) {
 t.Parallel()

 if _, err := validateColumnColor(nil); err == nil {
 t.Fatalf("input=nil expected.error actual.error=nil")
 }

 valid := map[string]interface{}{"bg": "#fff"}
 got, err := validateColumnColor(valid)
 if err != nil {
 t.Fatalf("input.valid expected.error=nil actual.error=%v", err)
 }
 if got["bg"] != "#fff" {
 t.Fatalf("expected.bg=#fff actual.bg=%v", got["bg"])
 }

 oversized := map[string]interface{}{"blob": strings.Repeat("x", maxColumnColorBytes+64)}
 if _, err := validateColumnColor(oversized); err == nil {
 t.Fatalf("input.payload>maxColumnColorBytes expected.error actual.error=nil")
 }
}

func TestBoardInternalValidateColumnStatusAndNumbers(t *testing.T) {
 t.Parallel()

 status := map[string]interface{}{
 "wip_limit": int64(3),
 "soft_limit": json.Number("4"),
 "hard_limit": float64(7),
 "is_done": true,
 "collapsed": false,
 }
 got, err := validateColumnStatus(status)
 if err != nil {
 t.Fatalf("input.valid expected.error=nil actual.error=%v", err)
 }
 if got["wip_limit"] == nil {
 t.Fatalf("expected.wip_limit present")
 }

 badLimit := map[string]interface{}{"wip_limit": -1}
 if _, err := validateColumnStatus(badLimit); err == nil {
 t.Fatalf("input.negative-limit expected.error actual.error=nil")
 }

 badFlag := map[string]interface{}{"is_done": "true"}
 if _, err := validateColumnStatus(badFlag); err == nil {
 t.Fatalf("input.flag-string expected.error actual.error=nil")
 }

 if _, ok := parseNonNegativeInt(json.Number("9")); !ok {
 t.Fatalf("input=json.Number(9) expected.ok=true actual.ok=false")
 }
 if _, ok := parseNonNegativeInt(float64(1.5)); ok {
 t.Fatalf("input=float64(1.5) expected.ok=false actual.ok=true")
 }
}
