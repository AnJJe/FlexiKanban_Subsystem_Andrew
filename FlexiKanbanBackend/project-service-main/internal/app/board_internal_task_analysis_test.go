package app

import (
 "errors"
 "testing"
 "github.com/google/uuid"
 "project-service-main/internal/domain"
)

func TestBoardInternalNormalizeAnalysisStatuses(t *testing.T) {
 t.Parallel()

 kano, err := normalizeKanoStatus("Must Be")
 if err != nil {
 t.Fatalf("input=Must Be expected.error=nil actual.error=%v", err)
 }
 if kano != "must_be" {
 t.Fatalf("expected.kano=must_be actual=%s", kano)
 }

 moscow, err := normalizeMoscowStatus("should-have")
 if err != nil {
 t.Fatalf("input=should-have expected.error=nil actual.error=%v", err)
 }
 if moscow != "should_have" {
 t.Fatalf("expected.moscow=should_have actual=%s", moscow)
 }

 if _, err := normalizeKanoStatus("unknown-value"); !errors.Is(err, domain.ErrInvalidInput) {
 t.Fatalf("input=unknown-value expected=ErrInvalidInput actual.error=%v", err)
 }
}

func TestBoardInternalNormalizeAnalysisRatingAndComment(t *testing.T) {
 t.Parallel()

 ratingValue := int64(77)
 ratingPtr := new(int64)
 *ratingPtr = ratingValue
 rating, err := normalizeAnalysisRating(ratingPtr)
 if err != nil {
 t.Fatalf("input.rating=77 expected.error=nil actual.error=%v", err)
 }
 if rating == nil {
 t.Fatalf("expected.rating pointer")
 }
 if *rating != 77 {
 t.Fatalf("expected.rating=77 actual=%d", *rating)
 }

 high := int64(101)
 highPtr := new(int64)
 *highPtr = high
 if _, err := normalizeAnalysisRating(highPtr); !errors.Is(err, domain.ErrInvalidInput) {
 t.Fatalf("input.rating=101 expected=ErrInvalidInput actual.error=%v", err)
 }

 commentPtr := new(string)
 *commentPtr = " useful note "
 comment, err := normalizeAnalysisComment(commentPtr)
 if err != nil {
 t.Fatalf("input.comment expected.error=nil actual.error=%v", err)
 }
 if comment == nil {
 t.Fatalf("expected.comment pointer")
 }
 if *comment != "useful note" {
 t.Fatalf("expected.comment=useful note actual.comment=%s", *comment)
 }
}

func TestBoardInternalTaskAnalysisSummaryHelpers(t *testing.T) {
 t.Parallel()

 aspect := new(domain.TaskAnalysisAspect)
 aspect.Status = "must_be"
 aspect.RatingQuantity = 2
 aspect.RatingSum = 8
 summary := appendAnalysisSummary(nil, aspect)
 if summary == nil {
 t.Fatalf("expected.summary non-nil")
 }
 if summary.Distribution["must_be"] != 1 {
 t.Fatalf("expected.distribution.must_be=1 actual=%d", summary.Distribution["must_be"])
 }

 finalized := finalizeAnalysisSummary(summary)
 if finalized.RatingAverage == nil {
 t.Fatalf("expected.rating-average pointer")
 }
 if *finalized.RatingAverage != 4 {
 t.Fatalf("expected.rating-average=4 actual=%v", *finalized.RatingAverage)
 }
}

func TestBoardInternalUniqueTaskIDs(t *testing.T) {
 t.Parallel()

 id1 := uuid.New()
 id2 := uuid.New()
 values := []uuid.UUID{uuid.Nil, id1, id1, id2}
 result := uniqueTaskIDs(values)
 if len(result) != 2 {
 t.Fatalf("input.values expected.unique=2 actual.unique=%d", len(result))
 }
 if result[0] != id1 {
 t.Fatalf("expected.first=id1 actual.first=%s", result[0])
 }
 if result[1] != id2 {
 t.Fatalf("expected.second=id2 actual.second=%s", result[1])
 }
}
