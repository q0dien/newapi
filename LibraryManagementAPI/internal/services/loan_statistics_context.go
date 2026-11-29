package services

import "context"

func (s *LoanService) StatisticsContext(
	ctx context.Context,
) (any, error) {
	if s.repo != nil {
		return s.repo.Statistics(ctx)
	}

	return s.Statistics(), nil
}
