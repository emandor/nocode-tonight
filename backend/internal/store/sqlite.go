package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sinergiairmandiri/water-treatment/backend/internal/model"
	"github.com/sinergiairmandiri/water-treatment/backend/migrations"
	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

type ContactStore interface {
	SaveContact(ctx context.Context, submission model.ContactSubmission) error
	ListContacts(ctx context.Context, limit int) ([]model.ContactRecord, error)
}

type ContentStore interface {
	ListServices(ctx context.Context) ([]model.ServiceRecord, error)
	ListProjects(ctx context.Context) ([]model.ProjectRecord, error)
	ListBlogPosts(ctx context.Context, limit int) ([]model.BlogPostRecord, error)
	GetBlogPostBySlug(ctx context.Context, slug string) (model.BlogPostRecord, bool, error)
}

type AuthStore interface {
	GetAdminUserByUsername(ctx context.Context, username string) (model.AdminUserRecord, bool, error)
}

type AdminContentStore interface {
	ContentStore
	CreateService(ctx context.Context, record model.ServiceRecord) (model.ServiceRecord, error)
	UpdateService(ctx context.Context, record model.ServiceRecord) (bool, error)
	DeleteService(ctx context.Context, id int64) (bool, error)

	CreateProject(ctx context.Context, record model.ProjectRecord) (model.ProjectRecord, error)
	UpdateProject(ctx context.Context, record model.ProjectRecord) (bool, error)
	DeleteProject(ctx context.Context, id int64) (bool, error)

	CreateBlogPost(ctx context.Context, record model.BlogPostRecord) (model.BlogPostRecord, error)
	UpdateBlogPost(ctx context.Context, record model.BlogPostRecord) (bool, error)
	DeleteBlogPost(ctx context.Context, id int64) (bool, error)

	ListSettings(ctx context.Context) ([]model.SettingRecord, error)
	UpsertSettings(ctx context.Context, settings map[string]string) error
}

type SQLiteStore struct {
	db *sql.DB
}

type sqlExecutor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func NewSQLiteStore(dbPath string) (*SQLiteStore, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("create db directory: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	store := &SQLiteStore{db: db}
	if err := store.configureSQLite(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := migrations.Apply(context.Background(), db); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := store.ensureSeedData(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}

	return store, nil
}

func (s *SQLiteStore) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *SQLiteStore) SaveContact(ctx context.Context, submission model.ContactSubmission) error {
	query := `
		INSERT INTO contacts (
			name,
			email,
			phone,
			company,
			service_interest,
			message,
			usage_type,
			capacity,
			water_source,
			timeline,
			created_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := s.db.ExecContext(
		ctx,
		query,
		submission.Name,
		submission.Email,
		submission.Phone,
		submission.Company,
		submission.ServiceInterest,
		submission.Message,
		submission.UsageType,
		submission.Capacity,
		submission.WaterSource,
		submission.Timeline,
		time.Now().UTC().Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("insert contact submission: %w", err)
	}

	return nil
}

func (s *SQLiteStore) configureSQLite(ctx context.Context) error {
	const query = `
		PRAGMA journal_mode = WAL;
		PRAGMA busy_timeout = 5000;
		PRAGMA foreign_keys = ON;
	`

	if _, err := s.db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("configure sqlite pragmas: %w", err)
	}

	return nil
}

func (s *SQLiteStore) ListContacts(ctx context.Context, limit int) ([]model.ContactRecord, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}

	query := `
		SELECT
			id,
			name,
			email,
			phone,
			company,
			service_interest,
			message,
			usage_type,
			capacity,
			water_source,
			timeline,
			created_at
		FROM contacts
		ORDER BY id DESC
		LIMIT ?
	`

	rows, err := s.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("query contacts: %w", err)
	}
	defer rows.Close()

	records := make([]model.ContactRecord, 0, limit)
	for rows.Next() {
		var record model.ContactRecord
		if err := rows.Scan(
			&record.ID,
			&record.Name,
			&record.Email,
			&record.Phone,
			&record.Company,
			&record.ServiceInterest,
			&record.Message,
			&record.UsageType,
			&record.Capacity,
			&record.WaterSource,
			&record.Timeline,
			&record.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan contact record: %w", err)
		}
		records = append(records, record)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate contact rows: %w", err)
	}

	return records, nil
}

func (s *SQLiteStore) GetAdminUserByUsername(ctx context.Context, username string) (model.AdminUserRecord, bool, error) {
	query := `
		SELECT id, username, password_hash
		FROM users
		WHERE username = ?
		LIMIT 1
	`

	var user model.AdminUserRecord
	err := s.db.QueryRowContext(ctx, query, username).Scan(&user.ID, &user.Username, &user.PasswordHash)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.AdminUserRecord{}, false, nil
		}
		return model.AdminUserRecord{}, false, fmt.Errorf("query admin user: %w", err)
	}

	return user, true, nil
}

func (s *SQLiteStore) ListServices(ctx context.Context) ([]model.ServiceRecord, error) {
	query := `
		SELECT
			id,
			slug,
			name,
			summary,
			details
		FROM services
		ORDER BY id ASC
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query services: %w", err)
	}
	defer rows.Close()

	records := make([]model.ServiceRecord, 0, 8)
	for rows.Next() {
		var record model.ServiceRecord
		if err := rows.Scan(
			&record.ID,
			&record.Slug,
			&record.Name,
			&record.Summary,
			&record.Details,
		); err != nil {
			return nil, fmt.Errorf("scan service record: %w", err)
		}
		records = append(records, record)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate service rows: %w", err)
	}

	return records, nil
}

func (s *SQLiteStore) CreateService(ctx context.Context, record model.ServiceRecord) (model.ServiceRecord, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	query := `
		INSERT INTO services (slug, name, summary, details, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	result, err := s.db.ExecContext(ctx, query, record.Slug, record.Name, record.Summary, record.Details, now, now)
	if err != nil {
		return model.ServiceRecord{}, fmt.Errorf("create service: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return model.ServiceRecord{}, fmt.Errorf("create service id: %w", err)
	}

	record.ID = id
	return record, nil
}

func (s *SQLiteStore) UpdateService(ctx context.Context, record model.ServiceRecord) (bool, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	query := `
		UPDATE services
		SET slug = ?, name = ?, summary = ?, details = ?, updated_at = ?
		WHERE id = ?
	`

	result, err := s.db.ExecContext(ctx, query, record.Slug, record.Name, record.Summary, record.Details, now, record.ID)
	if err != nil {
		return false, fmt.Errorf("update service: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("update service rows: %w", err)
	}

	return rows > 0, nil
}

func (s *SQLiteStore) DeleteService(ctx context.Context, id int64) (bool, error) {
	result, err := s.db.ExecContext(ctx, `DELETE FROM services WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("delete service: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("delete service rows: %w", err)
	}

	return rows > 0, nil
}

func (s *SQLiteStore) ListProjects(ctx context.Context) ([]model.ProjectRecord, error) {
	query := `
		SELECT
			id,
			slug,
			name,
			location,
			capacity,
			project_year,
			category,
			summary
		FROM projects
		ORDER BY project_year DESC, id DESC
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query projects: %w", err)
	}
	defer rows.Close()

	records := make([]model.ProjectRecord, 0, 8)
	for rows.Next() {
		var record model.ProjectRecord
		if err := rows.Scan(
			&record.ID,
			&record.Slug,
			&record.Name,
			&record.Location,
			&record.Capacity,
			&record.Year,
			&record.Category,
			&record.Summary,
		); err != nil {
			return nil, fmt.Errorf("scan project record: %w", err)
		}
		records = append(records, record)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate project rows: %w", err)
	}

	return records, nil
}

func (s *SQLiteStore) CreateProject(ctx context.Context, record model.ProjectRecord) (model.ProjectRecord, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	query := `
		INSERT INTO projects (
			slug,
			name,
			location,
			capacity,
			project_year,
			category,
			summary,
			created_at,
			updated_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	result, err := s.db.ExecContext(
		ctx,
		query,
		record.Slug,
		record.Name,
		record.Location,
		record.Capacity,
		record.Year,
		record.Category,
		record.Summary,
		now,
		now,
	)
	if err != nil {
		return model.ProjectRecord{}, fmt.Errorf("create project: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return model.ProjectRecord{}, fmt.Errorf("create project id: %w", err)
	}

	record.ID = id
	return record, nil
}

func (s *SQLiteStore) UpdateProject(ctx context.Context, record model.ProjectRecord) (bool, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	query := `
		UPDATE projects
		SET
			slug = ?,
			name = ?,
			location = ?,
			capacity = ?,
			project_year = ?,
			category = ?,
			summary = ?,
			updated_at = ?
		WHERE id = ?
	`

	result, err := s.db.ExecContext(
		ctx,
		query,
		record.Slug,
		record.Name,
		record.Location,
		record.Capacity,
		record.Year,
		record.Category,
		record.Summary,
		now,
		record.ID,
	)
	if err != nil {
		return false, fmt.Errorf("update project: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("update project rows: %w", err)
	}

	return rows > 0, nil
}

func (s *SQLiteStore) DeleteProject(ctx context.Context, id int64) (bool, error) {
	result, err := s.db.ExecContext(ctx, `DELETE FROM projects WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("delete project: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("delete project rows: %w", err)
	}

	return rows > 0, nil
}

func (s *SQLiteStore) ListBlogPosts(ctx context.Context, limit int) ([]model.BlogPostRecord, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	query := `
		SELECT
			id,
			slug,
			title,
			excerpt,
			content,
			published_at
		FROM blog_posts
		ORDER BY published_at DESC, id DESC
		LIMIT ?
	`

	rows, err := s.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("query blog posts: %w", err)
	}
	defer rows.Close()

	records := make([]model.BlogPostRecord, 0, limit)
	for rows.Next() {
		var record model.BlogPostRecord
		if err := rows.Scan(
			&record.ID,
			&record.Slug,
			&record.Title,
			&record.Excerpt,
			&record.Content,
			&record.PublishedAt,
		); err != nil {
			return nil, fmt.Errorf("scan blog post record: %w", err)
		}
		records = append(records, record)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate blog post rows: %w", err)
	}

	return records, nil
}

func (s *SQLiteStore) GetBlogPostBySlug(ctx context.Context, slug string) (model.BlogPostRecord, bool, error) {
	query := `
		SELECT
			id,
			slug,
			title,
			excerpt,
			content,
			published_at
		FROM blog_posts
		WHERE slug = ?
		LIMIT 1
	`

	var record model.BlogPostRecord
	err := s.db.QueryRowContext(ctx, query, slug).Scan(
		&record.ID,
		&record.Slug,
		&record.Title,
		&record.Excerpt,
		&record.Content,
		&record.PublishedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.BlogPostRecord{}, false, nil
		}
		return model.BlogPostRecord{}, false, fmt.Errorf("query blog post by slug: %w", err)
	}

	return record, true, nil
}

func (s *SQLiteStore) CreateBlogPost(ctx context.Context, record model.BlogPostRecord) (model.BlogPostRecord, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	query := `
		INSERT INTO blog_posts (slug, title, excerpt, content, published_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	result, err := s.db.ExecContext(ctx, query, record.Slug, record.Title, record.Excerpt, record.Content, record.PublishedAt, now, now)
	if err != nil {
		return model.BlogPostRecord{}, fmt.Errorf("create blog post: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return model.BlogPostRecord{}, fmt.Errorf("create blog post id: %w", err)
	}

	record.ID = id
	return record, nil
}

func (s *SQLiteStore) UpdateBlogPost(ctx context.Context, record model.BlogPostRecord) (bool, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	query := `
		UPDATE blog_posts
		SET
			slug = ?,
			title = ?,
			excerpt = ?,
			content = ?,
			published_at = ?,
			updated_at = ?
		WHERE id = ?
	`

	result, err := s.db.ExecContext(ctx, query, record.Slug, record.Title, record.Excerpt, record.Content, record.PublishedAt, now, record.ID)
	if err != nil {
		return false, fmt.Errorf("update blog post: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("update blog post rows: %w", err)
	}

	return rows > 0, nil
}

func (s *SQLiteStore) DeleteBlogPost(ctx context.Context, id int64) (bool, error) {
	result, err := s.db.ExecContext(ctx, `DELETE FROM blog_posts WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("delete blog post: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("delete blog post rows: %w", err)
	}

	return rows > 0, nil
}

func (s *SQLiteStore) ListSettings(ctx context.Context) ([]model.SettingRecord, error) {
	query := `
		SELECT id, key, value
		FROM settings
		ORDER BY key ASC
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query settings: %w", err)
	}
	defer rows.Close()

	records := make([]model.SettingRecord, 0, 16)
	for rows.Next() {
		var record model.SettingRecord
		if err := rows.Scan(&record.ID, &record.Key, &record.Value); err != nil {
			return nil, fmt.Errorf("scan setting record: %w", err)
		}
		records = append(records, record)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate setting rows: %w", err)
	}

	return records, nil
}

func (s *SQLiteStore) UpsertSettings(ctx context.Context, settings map[string]string) error {
	if len(settings) == 0 {
		return nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin settings transaction: %w", err)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	query := `
		INSERT INTO settings (key, value, updated_at)
		VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET
			value = excluded.value,
			updated_at = excluded.updated_at
	`

	for key, value := range settings {
		trimmedKey := strings.TrimSpace(key)
		if trimmedKey == "" {
			_ = tx.Rollback()
			return fmt.Errorf("upsert setting: empty key")
		}
		if _, err := tx.ExecContext(ctx, query, trimmedKey, value, now); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("upsert setting %q: %w", trimmedKey, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit settings transaction: %w", err)
	}

	return nil
}

func (s *SQLiteStore) ensureSeedData(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed transaction: %w", err)
	}

	if err := s.seedServices(ctx, tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := s.seedProjects(ctx, tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := s.seedBlogPosts(ctx, tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := s.seedAdminUser(ctx, tx); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed transaction: %w", err)
	}

	return nil
}

func (s *SQLiteStore) seedServices(ctx context.Context, exec sqlExecutor) error {
	now := time.Now().UTC().Format(time.RFC3339)
	seeds := []model.ServiceRecord{
		{
			Slug:    "water-treatment",
			Name:    "Water Treatment",
			Summary: "Desain dan instalasi sistem pengolahan air proses untuk industri dan komersial.",
			Details: "Mencakup pre-treatment, RO, disinfeksi, commissioning, dan optimasi parameter kualitas air.",
		},
		{
			Slug:    "depot-air",
			Name:    "Depot Air Minum",
			Summary: "Paket lengkap pembangunan depot air minum isi ulang berbasis standar higienitas.",
			Details: "Meliputi layout, peralatan, SOP sanitasi, pelatihan operator, serta pendampingan pengujian berkala.",
		},
		{
			Slug:    "amdk",
			Name:    "Pabrik AMDK",
			Summary: "Pendampingan engineering pabrik AMDK dari studi awal hingga kesiapan produksi.",
			Details: "Termasuk pemilihan lini produksi, utilitas, validasi kualitas air baku, dan strategi kepatuhan regulasi.",
		},
	}

	query := `
		INSERT INTO services (slug, name, summary, details, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(slug) DO UPDATE SET
			name = excluded.name,
			summary = excluded.summary,
			details = excluded.details,
			updated_at = excluded.updated_at
	`

	for _, seed := range seeds {
		if _, err := exec.ExecContext(ctx, query, seed.Slug, seed.Name, seed.Summary, seed.Details, now, now); err != nil {
			return fmt.Errorf("insert service seed %q: %w", seed.Slug, err)
		}
	}

	return nil
}

func (s *SQLiteStore) seedProjects(ctx context.Context, exec sqlExecutor) error {
	now := time.Now().UTC().Format(time.RFC3339)
	seeds := []model.ProjectRecord{
		{
			Slug:     "boiler-feed-bekasi",
			Name:     "Sistem Boiler Feed - Bekasi",
			Location: "Bekasi, Jawa Barat",
			Capacity: "20 m3/hari",
			Year:     2024,
			Category: "Manufacturing",
			Summary:  "Upgrade unit treatment untuk stabilitas TDS dan pengurangan downtime maintenance boiler.",
		},
		{
			Slug:     "depot-komersial-bandung",
			Name:     "Depot Air Komersial - Bandung",
			Location: "Bandung, Jawa Barat",
			Capacity: "10 m3/hari",
			Year:     2023,
			Category: "Retail",
			Summary:  "Implementasi depot air minum isi ulang dengan SOP sanitasi dan monitoring kualitas periodik.",
		},
		{
			Slug:     "pre-treatment-hotel-bali",
			Name:     "Pre-Treatment Hotel - Bali",
			Location: "Denpasar, Bali",
			Capacity: "35 m3/hari",
			Year:     2022,
			Category: "Hospitality",
			Summary:  "Optimalisasi pretreatment untuk peningkatan efisiensi membrane life-cycle dan kenyamanan operasional.",
		},
	}

	query := `
		INSERT INTO projects (
			slug,
			name,
			location,
			capacity,
			project_year,
			category,
			summary,
			created_at,
			updated_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(slug) DO UPDATE SET
			name = excluded.name,
			location = excluded.location,
			capacity = excluded.capacity,
			project_year = excluded.project_year,
			category = excluded.category,
			summary = excluded.summary,
			updated_at = excluded.updated_at
	`

	for _, seed := range seeds {
		if _, err := exec.ExecContext(
			ctx,
			query,
			seed.Slug,
			seed.Name,
			seed.Location,
			seed.Capacity,
			seed.Year,
			seed.Category,
			seed.Summary,
			now,
			now,
		); err != nil {
			return fmt.Errorf("insert project seed %q: %w", seed.Slug, err)
		}
	}

	return nil
}

func (s *SQLiteStore) seedBlogPosts(ctx context.Context, exec sqlExecutor) error {
	now := time.Now().UTC().Format(time.RFC3339)
	seeds := []model.BlogPostRecord{
		{
			Slug:        "memahami-tds-untuk-industri",
			Title:       "Memahami TDS untuk Sistem Air Industri",
			Excerpt:     "TDS memengaruhi performa utilitas air. Kenali parameter dan rentang target sesuai aplikasi.",
			Content:     "Total Dissolved Solids (TDS) menjadi indikator penting untuk menilai kualitas air proses. Dalam implementasi lapangan, target TDS perlu disesuaikan dengan karakteristik beban proses, jenis utilitas, dan toleransi peralatan. Monitoring berkala membantu menekan risiko scaling serta menstabilkan performa sistem.",
			PublishedAt: "2025-09-10T09:00:00Z",
		},
		{
			Slug:        "checklist-komisioning-ro",
			Title:       "Checklist Komisioning Unit RO",
			Excerpt:     "Langkah praktis sebelum unit reverse osmosis masuk tahap operasional penuh.",
			Content:     "Komisioning unit RO tidak hanya soal menyalakan sistem. Validasi flow, tekanan, recovery, kualitas permeate, serta flushing awal harus dilakukan secara disiplin. Dengan checklist yang benar, tim bisa meminimalkan risiko deviasi kualitas dan mempercepat stabilisasi operasi.",
			PublishedAt: "2025-07-18T09:00:00Z",
		},
		{
			Slug:        "strategi-higienitas-depot-air",
			Title:       "Strategi Higienitas untuk Depot Air Minum",
			Excerpt:     "Prinsip sanitasi dan kontrol proses yang konsisten menjaga kepercayaan pelanggan.",
			Content:     "Depot air minum yang berkelanjutan membutuhkan disiplin sanitasi harian, inspeksi berkala, serta dokumentasi yang rapi. Selain kualitas air produk, kebersihan area pengisian dan prosedur operator berperan besar terhadap kepuasan pelanggan dan kepatuhan regulasi.",
			PublishedAt: "2025-05-03T09:00:00Z",
		},
	}

	query := `
		INSERT INTO blog_posts (
			slug,
			title,
			excerpt,
			content,
			published_at,
			created_at,
			updated_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(slug) DO UPDATE SET
			title = excluded.title,
			excerpt = excluded.excerpt,
			content = excluded.content,
			published_at = excluded.published_at,
			updated_at = excluded.updated_at
	`

	for _, seed := range seeds {
		if _, err := exec.ExecContext(
			ctx,
			query,
			seed.Slug,
			seed.Title,
			seed.Excerpt,
			seed.Content,
			seed.PublishedAt,
			now,
			now,
		); err != nil {
			return fmt.Errorf("insert blog post seed %q: %w", seed.Slug, err)
		}
	}

	return nil
}

func (s *SQLiteStore) seedAdminUser(ctx context.Context, exec sqlExecutor) error {
	const countQuery = `SELECT COUNT(1) FROM users`

	var count int
	if err := exec.QueryRowContext(ctx, countQuery).Scan(&count); err != nil {
		return fmt.Errorf("count users: %w", err)
	}
	if count > 0 {
		return nil
	}

	username := envOrDefault("BACKEND_ADMIN_USERNAME", "admin")
	password := envOrDefault("BACKEND_ADMIN_PASSWORD", "dev-admin-password")
	if username == "" {
		return fmt.Errorf("seed admin user: empty username")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("seed admin user hash: %w", err)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	query := `
		INSERT INTO users (username, password_hash, created_at, updated_at)
		VALUES (?, ?, ?, ?)
	`

	if _, err := exec.ExecContext(ctx, query, username, string(hash), now, now); err != nil {
		return fmt.Errorf("insert admin user seed: %w", err)
	}

	return nil
}

func envOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
