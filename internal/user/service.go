package user

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateUser(name string) (int64, error) {
	if name == "" {
		return 0, ErrInvalidName
	}

	return s.repo.CreateUser(name)
}