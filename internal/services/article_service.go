package services

import (
	"fmt"

	"go-article-microservice/internal/models"
	"go-article-microservice/internal/repositories"
)

type ArticleService struct {
	repo *repositories.ArticleRepository
}

func NewArticleService(repo *repositories.ArticleRepository) *ArticleService {
	return &ArticleService{repo: repo}
}

func (s *ArticleService) CreateArticle(title, content, category, status string) (*models.Article, error) {
	validationErrors := models.ValidateArticle(title, content, category, status)
	if len(validationErrors) > 0 {
		return nil, validationErrors
	}

	article := &models.Article{
		Title:    title,
		Content:  content,
		Category: category,
		Status:   status,
	}

	if err := s.repo.Create(article); err != nil {
		return nil, fmt.Errorf("create article: %w", err)
	}

	// Fetch the created article to get timestamps
	created, err := s.repo.GetByID(article.ID)
	if err != nil {
		return article, nil // return article without timestamps if fetch fails
	}

	return created, nil
}

func (s *ArticleService) GetArticle(id int) (*models.Article, error) {
	article, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("get article: %w", err)
	}
	return article, nil
}

func (s *ArticleService) ListArticles(limit, offset int) ([]models.Article, int, error) {
	if limit <= 0 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	articles, total, err := s.repo.List(limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list articles: %w", err)
	}
	return articles, total, nil
}

func (s *ArticleService) UpdateArticle(id int, title, content, category, status string) (*models.Article, error) {
	// Check if article exists first
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("article not found")
	}

	validationErrors := models.ValidateArticle(title, content, category, status)
	if len(validationErrors) > 0 {
		return nil, validationErrors
	}

	if err := s.repo.Update(id, title, content, category, status); err != nil {
		return nil, fmt.Errorf("update article: %w", err)
	}

	// Fetch updated article
	updated, err := s.repo.GetByID(id)
	if err != nil {
		// Return existing with updated fields if fetch fails
		existing.Title = title
		existing.Content = content
		existing.Category = category
		existing.Status = status
		return existing, nil
	}

	return updated, nil
}

func (s *ArticleService) DeleteArticle(id int) error {
	if err := s.repo.Delete(id); err != nil {
		return fmt.Errorf("delete article: %w", err)
	}
	return nil
}
