package app

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cbt-backend/internal/cache"
	"cbt-backend/internal/config"
	"cbt-backend/internal/handler"
	"cbt-backend/internal/middleware"
	"cbt-backend/internal/repository"
	"cbt-backend/internal/service"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewRouter(cfg *config.Config, pool *pgxpool.Pool, cacheStore cache.Store) http.Handler {
	authRepo := repository.NewAuthRepository(pool)
	masterRepo := repository.NewMasterRepository(pool)
	questionRepo := repository.NewQuestionRepository(pool)
	examRepo := repository.NewExamRepository(pool)
	studentExamRepo := repository.NewStudentExamRepository(pool, examRepo, cacheStore)
	backofficeRepo := repository.NewBackofficeRepository(pool, examRepo, cacheStore)
	superAdminRepo := repository.NewSuperAdminRepository(pool, cacheStore)

	subSvc := service.NewSubscriptionService(cfg, cacheStore, authRepo)
	authSvc := service.NewAuthService(cfg, cacheStore, authRepo)
	studentXlsx := service.NewStudentExcelService(masterRepo, subSvc)
	storageSvc := service.NewStorageService(cfg)
	questionImportSvc := service.NewQuestionImportService(questionRepo, masterRepo, storageSvc)
	metricsSvc := service.NewSystemMetricsService(pool)

	authHandler := handler.NewAuthHandler(cfg, authSvc, subSvc)
	masterHandler := handler.NewMasterHandler(masterRepo, authRepo, subSvc, studentXlsx)
	questionHandler := handler.NewQuestionHandler(questionRepo, storageSvc, questionImportSvc)
	examHandler := handler.NewExamHandler(cfg, examRepo)
	studentExamHandler := handler.NewStudentExamHandler(studentExamRepo)
	backofficeHandler := handler.NewBackofficeHandler(cfg, backofficeRepo, examRepo, studentExamRepo, masterRepo, subSvc, storageSvc)
	superAdminHandler := handler.NewSuperAdminHandler(cfg, superAdminRepo, authRepo, authSvc, subSvc, metricsSvc)

	r := chi.NewRouter()
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.CORS(cfg))

	staffLoginLimiter := middleware.NewRateLimiter(20, time.Minute, "Terlalu banyak percobaan login. Silakan tunggu 1 menit lalu coba lagi.")
	studentLoginLimiter := middleware.NewRateLimiter(60, time.Minute, "Terlalu banyak percobaan login siswa. Silakan tunggu 1 menit lalu coba lagi.")
	resetDataLimiter := middleware.NewRateLimiter(5, time.Minute, "Terlalu banyak percobaan reset data. Silakan tunggu 1 menit lalu coba lagi.")

	// Static storage files (/storage/questions/*, /storage/settings/*)
	storageAbs, _ := filepath.Abs(cfg.StoragePath)
	_ = os.MkdirAll(filepath.Join(storageAbs, "questions"), 0o755)
	_ = os.MkdirAll(filepath.Join(storageAbs, "settings"), 0o755)
	r.Handle("/storage/*", http.StripPrefix("/storage/", http.FileServer(http.Dir(storageAbs))))

	r.Route("/api", func(api chi.Router) {
		api.Get("/health", authHandler.Health)
		api.Get("/public/settings", authHandler.PublicSettings)
		api.Get("/license", authHandler.License)

		// Public auth endpoints
		api.With(staffLoginLimiter.Middleware).Post("/auth/login", authHandler.StaffLogin)
		api.Post("/auth/logout", authHandler.Logout)
		api.With(studentLoginLimiter.Middleware).Post("/student/login", authHandler.StudentLogin)

		// Authenticated routes
		api.Group(func(protected chi.Router) {
			protected.Use(middleware.Authenticate(authSvc))
			protected.Use(middleware.SubscriptionGuard(subSvc))

			protected.Get("/auth/me", authHandler.Me)
			protected.Post("/auth/stop-impersonation", authHandler.StopImpersonation)
			protected.Put("/profile", authHandler.UpdateProfile)

			// Back-Office Superadmin endpoints
			protected.Route("/superadmin", func(sa chi.Router) {
				sa.Use(middleware.RequireRole("superadmin"))
				sa.Get("/dashboard", superAdminHandler.Dashboard)
				sa.Get("/system-metrics", superAdminHandler.SystemMetrics)
				sa.Get("/processes", superAdminHandler.ListProcesses)
				sa.Get("/live-exams", superAdminHandler.LiveExams)

				sa.Get("/schools", superAdminHandler.ListSchools)
				sa.Get("/schools/all", superAdminHandler.ListAllSchools)
				sa.Post("/schools", superAdminHandler.CreateSchool)
				sa.Get("/schools/{id}", superAdminHandler.ShowSchool)
				sa.Put("/schools/{id}", superAdminHandler.UpdateSchool)
				sa.Delete("/schools/{id}", superAdminHandler.DeleteSchool)

				sa.Get("/school-admins", superAdminHandler.ListSchoolAdmins)
				sa.Post("/school-admins", superAdminHandler.CreateSchoolAdmin)
				sa.Put("/school-admins/{id}", superAdminHandler.UpdateSchoolAdmin)
				sa.Delete("/school-admins/{id}", superAdminHandler.DeleteSchoolAdmin)
				sa.Post("/school-admins/{id}/impersonate", superAdminHandler.ImpersonateSchoolAdmin)
			})

			// Editor inline image upload (Admin & Guru)
			protected.With(middleware.RequireRole("admin", "guru")).
				Post("/editor/upload-image", questionHandler.UploadEditorImage)

			// Student endpoints
			protected.Route("/student", func(st chi.Router) {
				st.Use(middleware.RequireRole("student"))
				st.Post("/logout", authHandler.StudentLogout)
				st.Get("/dashboard", studentExamHandler.Dashboard)
				st.Get("/exams/{id}/confirmation", studentExamHandler.Confirmation)
				st.Post("/exams/{id}/start", studentExamHandler.StartExam)
				st.Get("/exams/{id}/workspace", studentExamHandler.Workspace)
				st.Get("/exams/{id}/time", studentExamHandler.Timer)
				st.Post("/exams/sync", studentExamHandler.SyncDraft)
				st.Post("/exams/{id}/leave", studentExamHandler.LeaveExam)
				st.Post("/exams/end", studentExamHandler.EndExam)
				st.Get("/exams/{id}/result", studentExamHandler.Result)
			})

			// Teacher endpoints (scoped by lesson_user)
			protected.Route("/guru", func(guru chi.Router) {
				guru.Use(middleware.RequireRole("guru"))
				guru.Get("/dashboard", backofficeHandler.TeacherDashboard)
				guru.Get("/lessons", masterHandler.ListLessons)
				guru.Get("/classrooms/all", masterHandler.ListAllClassrooms)

				guru.Get("/questions/export-format", questionHandler.ExportExcelFormat)
				guru.Get("/questions/export-format-word", questionHandler.ExportWordFormat)
				guru.Post("/questions/import", questionHandler.ImportExcel)
				guru.Post("/questions/import-word", questionHandler.ImportWord)
				guru.Delete("/questions/bulk-destroy", questionHandler.BulkDelete)
				guru.Get("/questions", questionHandler.List)
				guru.Post("/questions", questionHandler.Create)
				guru.Get("/questions/{id}", questionHandler.Show)
				guru.Put("/questions/{id}", questionHandler.Update)
				guru.Delete("/questions/{id}", questionHandler.Delete)

				guru.Get("/exams/all", examHandler.ListAllExams)
				guru.Get("/exams", examHandler.ListExams)
				guru.Post("/exams", examHandler.CreateExam)
				guru.Get("/exams/{id}", examHandler.ShowExam)
				guru.Put("/exams/{id}", examHandler.UpdateExam)
				guru.Delete("/exams/{id}", examHandler.DeleteExam)
				guru.Post("/exams/{id}/assign-questions-random", examHandler.AssignQuestionsRandom)
				guru.Post("/exams/{id}/assign-questions-manual", examHandler.AssignQuestionsManual)
				guru.Delete("/exams/{id}/questions/{questionId}", examHandler.RemoveQuestion)

				guru.Get("/exam-sessions", examHandler.ListSessions)
				guru.Post("/exam-sessions", examHandler.CreateSession)
				guru.Get("/exam-sessions/{id}", examHandler.ShowSession)
				guru.Put("/exam-sessions/{id}", examHandler.UpdateSession)
				guru.Delete("/exam-sessions/{id}", examHandler.DeleteSession)
				guru.Post("/exam-sessions/{id}/refresh-token", examHandler.RefreshToken)
				guru.Get("/exam-sessions/{id}/enroll", examHandler.ListEnrollable)
				guru.Post("/exam-sessions/{id}/enroll", examHandler.StoreEnroll)
				guru.Delete("/exam-sessions/{id}/enroll/{groupId}", examHandler.DestroyEnroll)

				guru.Get("/reports", backofficeHandler.ListReports)
				guru.Get("/reports/export", backofficeHandler.ExportReportExcel)
				guru.Get("/reports/{id}", backofficeHandler.ShowReport)
				guru.Get("/reports/{id}/analyze/{studentId}", backofficeHandler.AnalyzeReport)
				guru.Post("/reports/{id}/grade-answer", backofficeHandler.GradeAnswer)
				guru.Post("/reports/{id}/recalculate/{studentId}", backofficeHandler.RecalculateGrade)
				guru.Post("/reports/unblock/{gradeId}", backofficeHandler.UnblockStudent)
				guru.Post("/reports/finalize/{gradeId}", backofficeHandler.FinalizeStudent)

				guru.Get("/monitoring/sessions", backofficeHandler.ListMonitoringSessions)
				guru.Get("/monitoring/{sessionId}", backofficeHandler.ShowMonitoring)
				guru.Post("/monitoring/reset-session/{studentId}", backofficeHandler.ResetStudentLogin)

				guru.Get("/print-cards/config", backofficeHandler.PrintCardsConfig)
				guru.Get("/print-cards/classrooms/{classroomId}/students", backofficeHandler.PrintCardsClassroomStudents)
				guru.Post("/print-cards/data", backofficeHandler.BuildPrintCardsData)
			})

			// Admin endpoints
			protected.Route("/admin", func(admin chi.Router) {
				admin.Use(middleware.RequireRole("admin"))
				admin.Get("/dashboard", backofficeHandler.AdminDashboard)

				admin.Get("/lessons", masterHandler.ListLessons)
				admin.Get("/lessons/all", masterHandler.ListAllLessons)
				admin.Post("/lessons", masterHandler.CreateLesson)
				admin.Put("/lessons/{id}", masterHandler.UpdateLesson)
				admin.Delete("/lessons/{id}", masterHandler.DeleteLesson)

				admin.Get("/classrooms", masterHandler.ListClassrooms)
				admin.Get("/classrooms/all", masterHandler.ListAllClassrooms)
				admin.Post("/classrooms", masterHandler.CreateClassroom)
				admin.Put("/classrooms/{id}", masterHandler.UpdateClassroom)
				admin.Delete("/classrooms/{id}", masterHandler.DeleteClassroom)

				admin.Get("/users", masterHandler.ListTeachers)
				admin.Post("/users", masterHandler.CreateTeacher)
				admin.Put("/users/{id}", masterHandler.UpdateTeacher)
				admin.Delete("/users/{id}", masterHandler.DeleteTeacher)

				admin.Get("/students", masterHandler.ListStudents)
				admin.Post("/students", masterHandler.CreateStudent)
				admin.Put("/students/{id}", masterHandler.UpdateStudent)
				admin.Delete("/students/{id}", masterHandler.DeleteStudent)
				admin.Get("/students/export-format", masterHandler.ExportStudentFormat)
				admin.Post("/students/import", masterHandler.ImportStudents)

				admin.Get("/questions/export-format", questionHandler.ExportExcelFormat)
				admin.Get("/questions/export-format-word", questionHandler.ExportWordFormat)
				admin.Post("/questions/import", questionHandler.ImportExcel)
				admin.Post("/questions/import-word", questionHandler.ImportWord)
				admin.Delete("/questions/bulk-destroy", questionHandler.BulkDelete)
				admin.Get("/questions", questionHandler.List)
				admin.Post("/questions", questionHandler.Create)
				admin.Get("/questions/{id}", questionHandler.Show)
				admin.Put("/questions/{id}", questionHandler.Update)
				admin.Delete("/questions/{id}", questionHandler.Delete)

				admin.Get("/exams/all", examHandler.ListAllExams)
				admin.Get("/exams", examHandler.ListExams)
				admin.Post("/exams", examHandler.CreateExam)
				admin.Get("/exams/{id}", examHandler.ShowExam)
				admin.Put("/exams/{id}", examHandler.UpdateExam)
				admin.Delete("/exams/{id}", examHandler.DeleteExam)
				admin.Post("/exams/{id}/assign-questions-random", examHandler.AssignQuestionsRandom)
				admin.Post("/exams/{id}/assign-questions-manual", examHandler.AssignQuestionsManual)
				admin.Delete("/exams/{id}/questions/{questionId}", examHandler.RemoveQuestion)

				admin.Get("/exam-sessions", examHandler.ListSessions)
				admin.Post("/exam-sessions", examHandler.CreateSession)
				admin.Get("/exam-sessions/{id}", examHandler.ShowSession)
				admin.Put("/exam-sessions/{id}", examHandler.UpdateSession)
				admin.Delete("/exam-sessions/{id}", examHandler.DeleteSession)
				admin.Post("/exam-sessions/{id}/refresh-token", examHandler.RefreshToken)
				admin.Get("/exam-sessions/{id}/enroll", examHandler.ListEnrollable)
				admin.Post("/exam-sessions/{id}/enroll", examHandler.StoreEnroll)
				admin.Delete("/exam-sessions/{id}/enroll/{groupId}", examHandler.DestroyEnroll)

				admin.Get("/reports", backofficeHandler.ListReports)
				admin.Get("/reports/export", backofficeHandler.ExportReportExcel)
				admin.Get("/reports/{id}", backofficeHandler.ShowReport)
				admin.Get("/reports/{id}/analyze/{studentId}", backofficeHandler.AnalyzeReport)
				admin.Post("/reports/{id}/grade-answer", backofficeHandler.GradeAnswer)
				admin.Post("/reports/{id}/recalculate/{studentId}", backofficeHandler.RecalculateGrade)
				admin.Post("/reports/unblock/{gradeId}", backofficeHandler.UnblockStudent)
				admin.Post("/reports/finalize/{gradeId}", backofficeHandler.FinalizeStudent)

				admin.Get("/monitoring/sessions", backofficeHandler.ListMonitoringSessions)
				admin.Get("/monitoring/{sessionId}", backofficeHandler.ShowMonitoring)
				admin.Post("/monitoring/reset-session/{studentId}", backofficeHandler.ResetStudentLogin)

				admin.Get("/print-cards/config", backofficeHandler.PrintCardsConfig)
				admin.Get("/print-cards/classrooms/{classroomId}/students", backofficeHandler.PrintCardsClassroomStudents)
				admin.Post("/print-cards/template", backofficeHandler.UpdatePrintCardTemplate)
				admin.Delete("/print-cards/template", backofficeHandler.ResetPrintCardTemplate)
				admin.Post("/print-cards/data", backofficeHandler.BuildPrintCardsData)

				admin.Get("/settings", backofficeHandler.GetSettings)
				admin.Post("/settings", backofficeHandler.UpdateSettings)
				admin.Put("/settings", backofficeHandler.UpdateSettings)
				admin.Post("/settings/reset-data", resetDataLimiter.Middleware(http.HandlerFunc(backofficeHandler.ResetData)).ServeHTTP)
			})
		})
	})

	// Optional single-binary / single-container React SPA static serving
	if cfg.FrontendDistPath != "" {
		distAbs, err := filepath.Abs(cfg.FrontendDistPath)
		if err == nil {
			if info, statErr := os.Stat(distAbs); statErr == nil && info.IsDir() {
				fsHandler := http.FileServer(http.Dir(distAbs))
				r.Get("/*", func(w http.ResponseWriter, req *http.Request) {
					if strings.HasPrefix(req.URL.Path, "/api/") || strings.HasPrefix(req.URL.Path, "/storage/") {
						http.NotFound(w, req)
						return
					}
					cleanPath := filepath.Clean(req.URL.Path)
					fullPath := filepath.Join(distAbs, cleanPath)
					if st, err := os.Stat(fullPath); err == nil && !st.IsDir() {
						fsHandler.ServeHTTP(w, req)
						return
					}
					http.ServeFile(w, req, filepath.Join(distAbs, "index.html"))
				})
			}
		}
	}

	return r
}
