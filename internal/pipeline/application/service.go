package application

import (
	"context"
	"fmt"
	ba "github.com/enterprise-labs/fits-transient-pipeline/internal/background/application"
	ca "github.com/enterprise-labs/fits-transient-pipeline/internal/calibration/application"
	cal "github.com/enterprise-labs/fits-transient-pipeline/internal/calibration/domain"
	canda "github.com/enterprise-labs/fits-transient-pipeline/internal/candidate/application"
	candi "github.com/enterprise-labs/fits-transient-pipeline/internal/candidate/infrastructure"
	cata "github.com/enterprise-labs/fits-transient-pipeline/internal/catalog/application"
	catd "github.com/enterprise-labs/fits-transient-pipeline/internal/catalog/domain"
	da "github.com/enterprise-labs/fits-transient-pipeline/internal/difference/application"
	dd "github.com/enterprise-labs/fits-transient-pipeline/internal/difference/domain"
	fa "github.com/enterprise-labs/fits-transient-pipeline/internal/fits/application"
	ia "github.com/enterprise-labs/fits-transient-pipeline/internal/image/adapter"
	id "github.com/enterprise-labs/fits-transient-pipeline/internal/image/domain"
	pd "github.com/enterprise-labs/fits-transient-pipeline/internal/pipeline/domain"
	sa "github.com/enterprise-labs/fits-transient-pipeline/internal/source/application"
	sd "github.com/enterprise-labs/fits-transient-pipeline/internal/source/domain"
	store "github.com/enterprise-labs/fits-transient-pipeline/internal/storage/domain"
	wa "github.com/enterprise-labs/fits-transient-pipeline/internal/wcs/application"
	wd "github.com/enterprise-labs/fits-transient-pipeline/internal/wcs/domain"
	"io"
	"sync"
	"time"
)

type Service struct {
	mu               sync.RWMutex
	objects          store.Store
	reader           fa.Reader
	images           map[string]*id.Image
	exposures        map[string]pd.Exposure
	candidates       *candi.Store
	catalog          *cata.Service
	calibration      cal.Set
	detection        sd.DetectionConfig
	algorithmVersion string
	datasetVersion   string
	budget           int64
}

func New(objects store.Store, candidates *candi.Store, catalog *cata.Service, budget int64) *Service {
	if budget <= 0 {
		budget = 256 << 20
	}
	return &Service{objects: objects, reader: fa.Reader{Budget: budget}, images: map[string]*id.Image{}, exposures: map[string]pd.Exposure{}, candidates: candidates, catalog: catalog, detection: sd.DetectionConfig{ThresholdSigma: 4, MinPixels: 1, KernelRadius: 1, MaxSources: 1000}, algorithmVersion: "pipeline-v1", datasetVersion: "dataset-v1", budget: budget}
}
func (s *Service) SetCalibration(set cal.Set) { s.mu.Lock(); defer s.mu.Unlock(); s.calibration = set }
func (s *Service) Import(ctx context.Context, id string, body io.Reader, size int64) (pd.Exposure, error) {
	if id == "" {
		return pd.Exposure{}, fmt.Errorf("exposure id required")
	}
	key := "exposures/" + id + ".fits"
	object, err := s.objects.Put(ctx, key, body, size)
	if err != nil {
		return pd.Exposure{}, fmt.Errorf("store exposure: %w", err)
	}
	stream, _, err := s.objects.Open(ctx, key)
	if err != nil {
		return pd.Exposure{}, fmt.Errorf("open stored exposure: %w", err)
	}
	defer stream.Close()
	images, hdus, err := s.reader.Read(ctx, stream)
	if err != nil {
		return pd.Exposure{}, fmt.Errorf("parse FITS: %w", err)
	}
	if len(images) == 0 || len(hdus) == 0 {
		return pd.Exposure{}, fmt.Errorf("FITS contains no 2D image")
	}
	exposure := pd.Exposure{ID: id, ObjectKey: key, SHA256: object.SHA256, Size: object.Size, HDU: hdus[0], DatasetVersion: s.datasetVersion, AlgorithmVersion: s.algorithmVersion, ImportedAt: time.Now().UTC()}
	s.mu.Lock()
	s.images[id] = images[0]
	s.exposures[id] = exposure
	s.mu.Unlock()
	return exposure, nil
}
func (s *Service) Process(ctx context.Context, id, referenceID string) (pd.ProcessResult, error) {
	s.mu.RLock()
	science := s.images[id]
	reference := s.images[referenceID]
	set := s.calibration
	config := s.detection
	exposure, ok := s.exposures[id]
	s.mu.RUnlock()
	if !ok || science == nil {
		return pd.ProcessResult{}, fmt.Errorf("science exposure not found")
	}
	working := science.Clone()
	if err := ca.Apply(ctx, working, set); err != nil {
		return pd.ProcessResult{}, fmt.Errorf("calibrate science: %w", err)
	}
	detectionImage := working
	evidence := []string{"fits_parse", "calibration"}
	if referenceID != "" {
		if reference == nil {
			return pd.ProcessResult{}, fmt.Errorf("reference exposure not found")
		}
		ref := reference.Clone()
		if err := ca.Apply(ctx, ref, set); err != nil {
			return pd.ProcessResult{}, fmt.Errorf("calibrate reference: %w", err)
		}
		difference, err := da.Subtract(ctx, working, ref, dd.Config{Scale: false, Sigma: 4})
		if err != nil {
			return pd.ProcessResult{}, fmt.Errorf("subtract reference: %w", err)
		}
		detectionImage, err = ia.FromDifference(difference, s.budget)
		if err != nil {
			return pd.ProcessResult{}, err
		}
		detectionImage.Header = working.Header
		evidence = append(evidence, "registration_identity", "psf_identity", "difference")
	}
	background, err := ba.Estimate(ctx, detectionImage, 16)
	if err != nil {
		return pd.ProcessResult{}, fmt.Errorf("estimate background: %w", err)
	}
	sources, err := sa.Detect(ctx, detectionImage, background, config)
	if err != nil {
		return pd.ProcessResult{}, fmt.Errorf("detect sources: %w", err)
	}
	var wcs *wd.TAN
	if model, err := wa.FromHeader(working.Header); err == nil {
		wcs = &model
		evidence = append(evidence, "wcs_tan")
	}
	matcher := func(ra, dec, radius float64) ([]catd.Match, error) { return s.catalog.Match(ctx, ra, dec, radius) }
	items, err := canda.Build(ctx, id, sources, wcs, matcher)
	if err != nil {
		return pd.ProcessResult{}, fmt.Errorf("build candidates: %w", err)
	}
	if err := s.candidates.Save(ctx, id, items); err != nil {
		return pd.ProcessResult{}, err
	}
	now := time.Now().UTC()
	exposure.ProcessedAt = &now
	exposure.CandidateCount = len(items)
	s.mu.Lock()
	s.exposures[id] = exposure
	s.mu.Unlock()
	return pd.ProcessResult{Exposure: exposure, Sources: len(sources), Candidates: len(items), ReferenceID: referenceID, BackgroundCells: len(background.Cells), Evidence: evidence}, nil
}
func (s *Service) Get(id string) (pd.Exposure, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.exposures[id]
	return e, ok
}
func (s *Service) List() []pd.Exposure {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]pd.Exposure, 0, len(s.exposures))
	for _, e := range s.exposures {
		out = append(out, e)
	}
	return out
}
func (s *Service) Candidates(ctx context.Context, id string) (interface{}, error) {
	return s.candidates.List(ctx, id)
}
