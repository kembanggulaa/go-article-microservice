package repositories

import (
	"database/sql"
	"fmt"

	"go-article-microservice/internal/models"
)

type ArticleRepository struct {
	db *sql.DB
}

func NewArticleRepository(db *sql.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

func (r *ArticleRepository) Create(article *models.Article) error {
	result, err := r.db.Exec(
		"INSERT INTO posts (title, content, category, status) VALUES (?, ?, ?, ?)",
		article.Title, article.Content, article.Category, article.Status,
	)
	if err != nil {
		return fmt.Errorf("insert article: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get last insert id: %w", err)
	}

	article.ID = int(id)
	return nil
}

func (r *ArticleRepository) GetByID(id int) (*models.Article, error) {
	var article models.Article
	err := r.db.QueryRow(
		"SELECT id, title, content, category, status, created_date, updated_date FROM posts WHERE id = ?",
		id,
	).Scan(&article.ID, &article.Title, &article.Content, &article.Category, &article.Status, &article.CreatedDate, &article.UpdatedDate)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("article not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get article by id: %w", err)
	}

	return &article, nil
}

func (r *ArticleRepository) List(limit, offset int) ([]models.Article, int, error) {
	var total int
	err := r.db.QueryRow("SELECT COUNT(*) FROM posts").Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count articles: %w", err)
	}

	rows, err := r.db.Query(
		"SELECT id, title, content, category, status, created_date, updated_date FROM posts LIMIT ? OFFSET ?",
		limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list articles: %w", err)
	}
	defer rows.Close()

	var articles []models.Article
	for rows.Next() {
		var article models.Article
		err := rows.Scan(&article.ID, &article.Title, &article.Content, &article.Category, &article.Status, &article.CreatedDate, &article.UpdatedDate)
		if err != nil {
			return nil, 0, fmt.Errorf("scan article: %w", err)
		}
		articles = append(articles, article)
	}

	return articles, total, nil
}

func (r *ArticleRepository) Update(id int, title, content, category, status string) error {
	result, err := r.db.Exec(
		"UPDATE posts SET title = ?, content = ?, category = ?, status = ? WHERE id = ?",
		title, content, category, status, id,
	)
	if err != nil {
		return fmt.Errorf("update article: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("article not found")
	}

	return nil
}

func (r *ArticleRepository) Delete(id int) error {
	result, err := r.db.Exec("DELETE FROM posts WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete article: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("article not found")
	}

	return nil
}
