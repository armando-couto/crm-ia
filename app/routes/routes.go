package routes

import (
	"github.com/armando-couto/crm-ia/app/controllers"
	"github.com/armando-couto/crm-ia/app/middleware"
	"github.com/armando-couto/crm-ia/app/models"
	"github.com/armando-couto/crm-ia/app/utils"

	"github.com/kataras/iris/v12"
)

// Register configura todas as rotas da API e o serviço do front (SPA Vue).
func Register(app *iris.Application) {
	api := app.Party("/api/v1")

	// Rotas públicas de autenticação.
	api.Post("/auth/login", controllers.Login)
	api.Post("/auth/forgot", controllers.ForgotPassword)
	api.Post("/auth/reset", controllers.ResetPassword)

	// Rotas autenticadas.
	auth := api.Party("", middleware.JWTAuth)

	// can encurta a proteção por permissão nas rotas abaixo.
	can := middleware.RequirePermission

	auth.Get("/me", controllers.Me)
	auth.Put("/me", controllers.UpdateMe)
	auth.Get("/me/notifications", controllers.GetMyNotifications)
	auth.Put("/me/notifications", controllers.UpdateMyNotifications)
	auth.Get("/me/permissions", controllers.MyPermissions)

	// Usuários e equipes: visíveis a todos (para atribuir donos), gestão restrita.
	auth.Get("/users", controllers.ListUsers)
	auth.Post("/users", can(models.PermSettingsUsers), controllers.CreateUser)
	auth.Put("/users/{id:int64}", can(models.PermSettingsUsers), controllers.UpdateUserByID)
	auth.Delete("/users/{id:int64}", can(models.PermSettingsUsers), controllers.DeactivateUser)
	auth.Post("/users/{id:int64}/resend-invite", can(models.PermSettingsUsers), controllers.ResendUserInvite)

	auth.Get("/teams", controllers.ListTeams)
	auth.Post("/teams", can(models.PermSettingsUsers), controllers.CreateTeam)
	auth.Put("/teams/{id:int64}", can(models.PermSettingsUsers), controllers.UpdateTeam)
	auth.Delete("/teams/{id:int64}", can(models.PermSettingsUsers), controllers.DeleteTeam)

	auth.Get("/contacts", can(models.PermContactsView), controllers.ListContacts)
	auth.Post("/contacts", can(models.PermContactsEdit), controllers.CreateContact)
	auth.Get("/contacts/stats", can(models.PermContactsView), controllers.ContactStatsHandler)
	auth.Post("/contacts/bulk", can(models.PermContactsEdit), controllers.BulkContacts)
	auth.Get("/contacts/export", can(models.PermContactsExport), controllers.ExportContacts)
	auth.Post("/contacts/import", can(models.PermContactsImport), controllers.ImportContacts)

	// Centro de importações: cargas de CSV/XLSX com histórico.
	auth.Get("/imports", can(models.PermContactsImport), controllers.ListImports)
	auth.Post("/imports", can(models.PermContactsImport), controllers.RunImportHandler)
	auth.Get("/contacts/{id:int64}", can(models.PermContactsView), controllers.GetContact)
	auth.Put("/contacts/{id:int64}", can(models.PermContactsEdit), controllers.UpdateContact)
	auth.Delete("/contacts/{id:int64}", can(models.PermContactsDelete), controllers.DeleteContact)

	auth.Get("/companies", can(models.PermCompaniesView), controllers.ListCompanies)
	auth.Post("/companies", can(models.PermCompaniesEdit), controllers.CreateCompany)
	auth.Get("/companies/{id:int64}", can(models.PermCompaniesView), controllers.GetCompany)
	auth.Put("/companies/{id:int64}", can(models.PermCompaniesEdit), controllers.UpdateCompany)
	auth.Delete("/companies/{id:int64}", can(models.PermCompaniesDelete), controllers.DeleteCompany)

	// Inteligência de empresas: consulta pública de CNPJ e enriquecimento
	// por Receita Federal, BigDataCorp e Serasa (docs/FUNIL-E-INTELIGENCIA.md).
	auth.Get("/cnpj/{cnpj:string}", can(models.PermCompaniesEdit), controllers.LookupCNPJ)
	auth.Get("/companies/{id:int64}/intel", can(models.PermCompaniesView), controllers.CompanyIntel)
	auth.Delete("/companies/{id:int64}/intel", can(models.PermCompaniesEnrich), controllers.DeleteCompanyIntel)
	auth.Post("/companies/{id:int64}/enrich/preview", can(models.PermCompaniesEnrich), controllers.EnrichPreview)
	auth.Post("/companies/{id:int64}/enrich/apply", can(models.PermCompaniesEnrich), controllers.EnrichApply)
	auth.Post("/companies/enrich/bulk", can(models.PermCompaniesEnrich), controllers.EnrichBulk)
	auth.Get("/settings/enrichment", can(models.PermSettingsIntegrations), controllers.GetEnrichmentSettings)
	auth.Put("/settings/enrichment", can(models.PermSettingsIntegrations), controllers.UpdateEnrichmentSettings)
	auth.Post("/settings/enrichment/test", can(models.PermSettingsIntegrations), controllers.TestEnrichmentProvider)
	auth.Get("/settings/enrichment/usage", can(models.PermSettingsIntegrations), controllers.EnrichmentUsage)

	auth.Get("/pipelines", controllers.ListPipelines)
	pipelines := auth.Party("", can(models.PermSettingsPipelines))
	pipelines.Post("/pipelines", controllers.CreatePipeline)
	pipelines.Put("/pipelines/{id:int64}", controllers.UpdatePipeline)
	pipelines.Delete("/pipelines/{id:int64}", controllers.DeletePipeline)
	pipelines.Post("/pipelines/{id:int64}/stages", controllers.CreateStage)
	pipelines.Post("/pipelines/{id:int64}/stages/reorder", controllers.ReorderStages)
	pipelines.Put("/stages/{id:int64}", controllers.UpdateStage)
	pipelines.Delete("/stages/{id:int64}", controllers.DeleteStage)

	auth.Get("/deals", can(models.PermDealsView), controllers.ListDeals)
	auth.Get("/deals/board", can(models.PermDealsView), controllers.DealsBoard)
	auth.Get("/deals/export", can(models.PermDealsExport), controllers.ExportDeals)
	auth.Post("/deals", can(models.PermDealsEdit), controllers.CreateDeal)
	auth.Get("/deals/{id:int64}", can(models.PermDealsView), controllers.GetDeal)
	auth.Put("/deals/{id:int64}", can(models.PermDealsEdit), controllers.UpdateDeal)
	auth.Patch("/deals/{id:int64}/stage", can(models.PermDealsEdit), controllers.MoveDeal)
	auth.Patch("/deals/{id:int64}/close", can(models.PermDealsEdit), controllers.CloseDealHandler)
	auth.Patch("/deals/{id:int64}/forecast", can(models.PermDealsEdit), controllers.SetDealForecastCategory)
	auth.Delete("/deals/{id:int64}", can(models.PermDealsDelete), controllers.DeleteDeal)

	// Funil visual para reuniões de pipeline (docs/FUNIL-E-INTELIGENCIA.md).
	auth.Get("/funil", can(models.PermDealsView), controllers.Funil)

	auth.Get("/tasks", can(models.PermTasksView), controllers.ListTasks)
	auth.Post("/tasks", can(models.PermTasksEdit), controllers.CreateTask)
	auth.Put("/tasks/{id:int64}", can(models.PermTasksEdit), controllers.UpdateTask)
	auth.Patch("/tasks/{id:int64}/toggle", can(models.PermTasksEdit), controllers.ToggleTask)
	auth.Delete("/tasks/{id:int64}", can(models.PermTasksEdit), controllers.DeleteTask)

	auth.Get("/activities", controllers.ListActivities)
	auth.Post("/activities", controllers.CreateActivityHandler)
	auth.Post("/emails", can(models.PermEmailSend), controllers.SendEmail)

	auth.Get("/tickets", can(models.PermTicketsView), controllers.ListTickets)
	auth.Post("/tickets", can(models.PermTicketsEdit), controllers.CreateTicket)
	auth.Get("/tickets/{id:int64}", can(models.PermTicketsView), controllers.GetTicket)
	auth.Put("/tickets/{id:int64}", can(models.PermTicketsEdit), controllers.UpdateTicket)
	auth.Delete("/tickets/{id:int64}", can(models.PermTicketsDelete), controllers.DeleteTicket)

	auth.Get("/lists", can(models.PermListsView), controllers.ListContactLists)
	auth.Post("/lists", can(models.PermListsManage), controllers.CreateContactList)
	auth.Get("/lists/{id:int64}", can(models.PermListsView), controllers.GetContactList)
	auth.Put("/lists/{id:int64}", can(models.PermListsManage), controllers.UpdateContactList)
	auth.Delete("/lists/{id:int64}", can(models.PermListsManage), controllers.DeleteContactList)
	auth.Get("/lists/{id:int64}/contacts", can(models.PermListsView), controllers.ListMembers)
	auth.Post("/lists/{id:int64}/contacts", can(models.PermListsManage), controllers.AddMember)
	auth.Delete("/lists/{id:int64}/contacts/{contactId:int64}", can(models.PermListsManage), controllers.RemoveMember)

	auth.Get("/projects", can(models.PermProjectsView), controllers.ListProjects)
	auth.Post("/projects", can(models.PermProjectsEdit), controllers.CreateProject)
	auth.Get("/projects/{id:int64}", can(models.PermProjectsView), controllers.GetProject)
	auth.Put("/projects/{id:int64}", can(models.PermProjectsEdit), controllers.UpdateProject)
	auth.Delete("/projects/{id:int64}", can(models.PermProjectsEdit), controllers.DeleteProject)

	auth.Get("/conversations", can(models.PermInboxView), controllers.ListConversations)
	auth.Get("/conversations/{id:int64}", can(models.PermInboxView), controllers.GetConversation)
	auth.Post("/conversations/{id:int64}/reply", can(models.PermInboxReply), controllers.ReplyConversation)
	auth.Patch("/conversations/{id:int64}/status", can(models.PermInboxReply), controllers.SetConversationStatus)
	auth.Patch("/conversations/{id:int64}/owner", can(models.PermInboxReply), controllers.AssignConversation)
	auth.Post("/conversations/{id:int64}/comments", can(models.PermInboxView), controllers.AddConversationComment)

	auth.Get("/calls", can(models.PermCallsView), controllers.ListCalls)
	auth.Post("/calls", can(models.PermCallsLog), controllers.CreateCall)
	auth.Delete("/calls/{id:int64}", can(models.PermCallsLog), controllers.DeleteCall)

	auth.Get("/meetings", can(models.PermMeetingsView), controllers.ListMeetings)
	auth.Post("/meetings", can(models.PermMeetingsManage), controllers.CreateMeeting)
	auth.Put("/meetings/{id:int64}", can(models.PermMeetingsManage), controllers.UpdateMeeting)
	auth.Delete("/meetings/{id:int64}", can(models.PermMeetingsManage), controllers.DeleteMeeting)

	auth.Get("/playbooks", can(models.PermLibraryView), controllers.ListPlaybooks)
	auth.Post("/playbooks", can(models.PermLibraryManage), controllers.CreatePlaybook)
	auth.Put("/playbooks/{id:int64}", can(models.PermLibraryManage), controllers.UpdatePlaybook)
	auth.Delete("/playbooks/{id:int64}", can(models.PermLibraryManage), controllers.DeletePlaybook)

	auth.Get("/templates", can(models.PermLibraryView), controllers.ListMessageTemplates)
	auth.Post("/templates", can(models.PermLibraryManage), controllers.CreateMessageTemplate)
	auth.Put("/templates/{id:int64}", can(models.PermLibraryManage), controllers.UpdateMessageTemplate)
	auth.Delete("/templates/{id:int64}", can(models.PermLibraryManage), controllers.DeleteMessageTemplate)
	auth.Get("/templates/{id:int64}/render", can(models.PermLibraryView), controllers.RenderMessageTemplate)

	auth.Get("/snippets", can(models.PermLibraryView), controllers.ListSnippets)
	auth.Post("/snippets", can(models.PermLibraryManage), controllers.CreateSnippet)
	auth.Put("/snippets/{id:int64}", can(models.PermLibraryManage), controllers.UpdateSnippet)
	auth.Delete("/snippets/{id:int64}", can(models.PermLibraryManage), controllers.DeleteSnippet)

	auth.Get("/settings/contact-form", controllers.GetContactForm)
	auth.Put("/settings/contact-form", can(models.PermSettingsForms), controllers.UpdateContactForm)
	auth.Get("/settings/deal-form", controllers.GetDealForm)
	auth.Put("/settings/deal-form", can(models.PermSettingsForms), controllers.UpdateDealForm)

	auth.Get("/properties", controllers.ListProperties)
	auth.Get("/properties/values", controllers.GetPropertyValues)
	auth.Put("/properties/values", controllers.SavePropertyValues)
	auth.Post("/properties", can(models.PermSettingsProperties), controllers.CreateProperty)
	auth.Put("/properties/{id:int64}", can(models.PermSettingsProperties), controllers.UpdateProperty)
	auth.Delete("/properties/{id:int64}", can(models.PermSettingsProperties), controllers.DeleteProperty)

	// Permissões por perfil (matriz configurável).
	auth.Get("/permissions", can(models.PermSettingsPermissions), controllers.GetPermissions)
	auth.Put("/permissions", can(models.PermSettingsPermissions), controllers.UpdatePermissions)

	// Trilha de auditoria (quem fez o quê).
	auth.Get("/audit", can(models.PermSettingsAudit), controllers.ListAuditLog)

	// Espaço de trabalho de vendas: o dia da pessoa que vende.
	auth.Get("/workspace", controllers.WorkspaceHandler)
	auth.Put("/workspace/dashboard", controllers.SetWorkspaceDashboard)

	// Painéis: conjuntos de relatórios montados pela equipe.
	auth.Get("/panels", can(models.PermReportsView), controllers.ListPanels)
	auth.Post("/panels", can(models.PermReportsManage), controllers.CreatePanel)
	auth.Get("/panels/{id:int64}", can(models.PermReportsView), controllers.GetPanel)
	auth.Put("/panels/{id:int64}", can(models.PermReportsManage), controllers.UpdatePanelByID)
	auth.Delete("/panels/{id:int64}", can(models.PermReportsManage), controllers.DeletePanelByID)
	auth.Post("/panels/{id:int64}/items", can(models.PermReportsManage), controllers.AddPanelItem)
	auth.Delete("/panels/{id:int64}/items/{itemId:int64}", can(models.PermReportsManage), controllers.RemovePanelItem)

	// Previsão, metas e análise de vendas.
	auth.Get("/forecast", can(models.PermForecastView), controllers.ForecastHandler)
	auth.Get("/forecast/categories", can(models.PermForecastView), controllers.CategoryForecastHandler)
	auth.Get("/forecast/submission", can(models.PermForecastView), controllers.MySubmissionHandler)
	auth.Put("/forecast/submission", can(models.PermForecastView), controllers.SubmitForecast)
	auth.Get("/sales-analytics", can(models.PermForecastView), controllers.SalesAnalyticsHandler)
	auth.Get("/goals", can(models.PermForecastView), controllers.ListGoals)
	auth.Put("/goals", can(models.PermGoalsManage), controllers.SaveGoal)

	// Metas acompanhadas (Insights): tipo, métrica, funil e duração.
	auth.Get("/tracked-goals", can(models.PermForecastView), controllers.ListTrackedGoals)
	auth.Post("/tracked-goals", can(models.PermGoalsManage), controllers.CreateTrackedGoal)
	auth.Get("/tracked-goals/{id:int64}", can(models.PermForecastView), controllers.TrackedGoalProgressHandler)
	auth.Put("/tracked-goals/{id:int64}", can(models.PermGoalsManage), controllers.UpdateTrackedGoalByID)
	auth.Delete("/tracked-goals/{id:int64}", can(models.PermGoalsManage), controllers.DeleteTrackedGoalByID)

	// Contas-alvo: empresas que a equipe escolheu perseguir.
	auth.Get("/target-accounts", can(models.PermCompaniesView), controllers.ListTargetAccounts)
	auth.Put("/companies/{id:int64}/target", can(models.PermCompaniesEdit), controllers.SetTargetAccount)

	// Relatórios montados pela equipe.
	auth.Get("/reports", can(models.PermReportsView), controllers.ListReports)
	auth.Post("/reports", can(models.PermReportsManage), controllers.CreateReport)
	auth.Post("/reports/preview", can(models.PermReportsView), controllers.PreviewReport)
	auth.Get("/reports/{id:int64}/run", can(models.PermReportsView), controllers.RunReportByID)
	auth.Put("/reports/{id:int64}", can(models.PermReportsManage), controllers.UpdateReportByID)
	auth.Delete("/reports/{id:int64}", can(models.PermReportsManage), controllers.DeleteReportByID)

	// Sequências de prospecção: cadência de e-mails automáticos e tarefas manuais.
	auth.Get("/sequences", can(models.PermAutomationsView), controllers.ListSequences)
	auth.Post("/sequences", can(models.PermAutomationsManage), controllers.CreateSequence)
	auth.Get("/sequences/enrollments", can(models.PermAutomationsView), controllers.ContactSequences)
	auth.Get("/sequences/{id:int64}", can(models.PermAutomationsView), controllers.GetSequence)
	auth.Put("/sequences/{id:int64}", can(models.PermAutomationsManage), controllers.UpdateSequenceByID)
	auth.Delete("/sequences/{id:int64}", can(models.PermAutomationsManage), controllers.DeleteSequenceByID)
	auth.Get("/sequences/{id:int64}/members", can(models.PermAutomationsView), controllers.ListSequenceMembers)
	auth.Post("/sequences/{id:int64}/enroll", can(models.PermAutomationsManage), controllers.EnrollInSequence)
	auth.Delete("/sequences/{id:int64}/members/{memberId:int64}", can(models.PermAutomationsManage), controllers.UnenrollFromSequence)

	// Automações e sequências.
	auth.Get("/automations", can(models.PermAutomationsView), controllers.ListAutomations)
	auth.Post("/automations", can(models.PermAutomationsManage), controllers.CreateAutomationHandler)
	auth.Put("/automations/{id:int64}", can(models.PermAutomationsManage), controllers.UpdateAutomationHandler)
	auth.Delete("/automations/{id:int64}", can(models.PermAutomationsManage), controllers.DeleteAutomationHandler)
	auth.Get("/automations/{id:int64}/runs", can(models.PermAutomationsView), controllers.ListAutomationRunsHandler)
	auth.Post("/automations/{id:int64}/run", can(models.PermAutomationsManage), controllers.RunAutomationNow)

	// Página de agendamento: cada pessoa configura a própria.
	auth.Get("/booking/me", can(models.PermMeetingsManage), controllers.GetMyBookingPage)
	auth.Put("/booking/me", can(models.PermMeetingsManage), controllers.SaveMyBookingPage)
	auth.Get("/booking", can(models.PermMeetingsView), controllers.ListBookingPages)

	// Formulários públicos de captura (administração).
	auth.Get("/forms", can(models.PermSettingsForms), controllers.ListPublicForms)
	auth.Post("/forms", can(models.PermSettingsForms), controllers.CreatePublicForm)
	auth.Put("/forms/{id:int64}", can(models.PermSettingsForms), controllers.UpdatePublicFormByID)
	auth.Delete("/forms/{id:int64}", can(models.PermSettingsForms), controllers.DeletePublicFormByID)
	auth.Get("/forms/{id:int64}/submissions", can(models.PermSettingsForms), controllers.ListFormSubmissions)

	// Duplicados: listar e mesclar (a mesclagem apaga o registro duplicado).
	auth.Get("/duplicates", can(models.PermContactsView), controllers.ListDuplicates)
	auth.Post("/duplicates/merge", can(models.PermRecordsMerge), controllers.MergeRecords)

	// Anexos de contatos, empresas, negócios e tickets.
	auth.Get("/attachments", can(models.PermFilesView), controllers.ListAttachments)
	auth.Post("/attachments", can(models.PermFilesManage), controllers.UploadAttachment)
	auth.Get("/attachments/{id:int64}/download", can(models.PermFilesView), controllers.DownloadAttachment)
	auth.Delete("/attachments/{id:int64}", can(models.PermFilesManage), controllers.DeleteAttachment)

	auth.Get("/views", controllers.ListViews)
	auth.Post("/views", can(models.PermViewsManage), controllers.CreateView)
	auth.Put("/views/{id:int64}", can(models.PermViewsManage), controllers.RenameView)
	auth.Delete("/views/{id:int64}", can(models.PermViewsManage), controllers.DeleteView)

	auth.Get("/dashboard", can(models.PermDashboardView), controllers.Dashboard)
	auth.Get("/search", controllers.Search)

	// Rastreio dos e-mails enviados (aberturas e cliques).
	auth.Get("/emails/sent", can(models.PermEmailSend), controllers.ListEmailMessages)
	auth.Get("/emails/stats", can(models.PermEmailSend), controllers.EmailStatsHandler)
	auth.Get("/emails/sent/{id:int64}", can(models.PermEmailSend), controllers.GetEmailMessage)

	// Identidade do ambiente, assistente de configuração e preferências da
	// empresa (e-mail, disparo). Leitura para qualquer usuário logado; escrita
	// só para quem administra usuários (perfil admin por padrão).
	auth.Get("/me/workspace", controllers.Workspace)
	auth.Get("/setup", controllers.SetupStatus)
	auth.Get("/setup/templates", controllers.SetupTemplates)
	auth.Get("/setup/templates/{codigo:string}", controllers.SetupTemplateDetail)
	auth.Post("/setup/template", can(models.PermSettingsUsers), controllers.SetupApplyTemplate)
	auth.Post("/setup/step", can(models.PermSettingsUsers), controllers.SetupStep)
	auth.Post("/setup/complete", can(models.PermSettingsUsers), controllers.SetupComplete)
	auth.Get("/settings/workspace", controllers.GetWorkspaceSettings)
	auth.Put("/settings/workspace", can(models.PermSettingsUsers), controllers.UpdateWorkspaceSettings)
	auth.Get("/settings/email", can(models.PermSettingsUsers), controllers.GetEmailSettings)
	auth.Put("/settings/email", can(models.PermSettingsUsers), controllers.UpdateEmailSettings)
	auth.Post("/settings/email/test", can(models.PermSettingsUsers), controllers.TestEmailSettings)
	auth.Get("/settings/sending", controllers.GetSendingSettings)
	auth.Put("/settings/sending", can(models.PermSettingsUsers), controllers.UpdateSendingSettings)

	// Meu plano: licença, faturas e forma de pagamento (repassado ao painel).
	auth.Get("/plano", can(models.PermSettingsUsers), controllers.MeuPlano)
	auth.Post("/plano/solicitacoes", can(models.PermSettingsUsers), controllers.SolicitarPlano)

	// Prospecção (docs/PROSPECCAO.md seções 6 a 9): leitura com
	// prospecting.view, escrita com prospecting.manage.
	auth.Get("/prospeccao", can(models.PermProspectingView), controllers.ProspeccaoResumo)
	auth.Get("/prospeccao/catalogos/{nome:string}", can(models.PermProspectingView), controllers.ProspeccaoCatalogo)
	auth.Get("/prospeccao/municipios/proximo", can(models.PermProspectingView), controllers.ProspeccaoMunicipioProximo)
	auth.Post("/prospeccao/contagem", can(models.PermProspectingView), controllers.ProspeccaoContagem)
	auth.Post("/prospeccao/previa", can(models.PermProspectingView), controllers.ProspeccaoPrevia)
	// Tela inicial (números da base, pesquisas recentes) e página da empresa.
	auth.Get("/prospeccao/estatisticas", can(models.PermProspectingView), controllers.ProspeccaoEstatisticas)
	auth.Get("/prospeccao/empresas/{cnpj:string}", can(models.PermProspectingView), controllers.ProspeccaoEmpresa)
	auth.Get("/prospeccao/pesquisas-recentes", can(models.PermProspectingView), controllers.ListProspPesquisasRecentes)
	auth.Post("/prospeccao/pesquisas-recentes", can(models.PermProspectingView), controllers.RegistrarProspPesquisaRecente)

	auth.Get("/prospeccao/segmentos", can(models.PermProspectingView), controllers.ListProspSegmentos)
	auth.Post("/prospeccao/segmentos", can(models.PermProspectingManage), controllers.CreateProspSegmento)
	auth.Put("/prospeccao/segmentos/{id:int64}", can(models.PermProspectingManage), controllers.UpdateProspSegmento)
	auth.Delete("/prospeccao/segmentos/{id:int64}", can(models.PermProspectingManage), controllers.DeleteProspSegmento)

	auth.Get("/prospeccao/listas", can(models.PermProspectingView), controllers.ListProspListas)
	auth.Post("/prospeccao/listas", can(models.PermProspectingManage), controllers.CreateProspLista)
	auth.Get("/prospeccao/listas/{id:int64}", can(models.PermProspectingView), controllers.GetProspLista)
	auth.Put("/prospeccao/listas/{id:int64}", can(models.PermProspectingManage), controllers.UpdateProspLista)
	auth.Delete("/prospeccao/listas/{id:int64}", can(models.PermProspectingManage), controllers.DeleteProspLista)
	auth.Get("/prospeccao/listas/{id:int64}/itens", can(models.PermProspectingView), controllers.ListProspItens)
	auth.Post("/prospeccao/listas/{id:int64}/itens/descartar", can(models.PermProspectingManage), controllers.DescartarProspItens)
	auth.Post("/prospeccao/listas/{id:int64}/itens/restaurar", can(models.PermProspectingManage), controllers.RestaurarProspItens)
	auth.Get("/prospeccao/listas/{id:int64}/exportar", can(models.PermProspectingView), controllers.ExportarProspLista)
	auth.Get("/prospeccao/itens/{id:int64}", can(models.PermProspectingView), controllers.GetProspItem)
	auth.Get("/prospeccao/jobs/{id:int64}", can(models.PermProspectingView), controllers.GetProspJob)
	auth.Post("/prospeccao/jobs/{id:int64}/cancelar", can(models.PermProspectingManage), controllers.CancelarProspJob)

	// Enriquecimento em lote (Who Lead) e envio ao CRM: sempre viram job.
	auth.Post("/prospeccao/listas/{id:int64}/enriquecer/estimativa", can(models.PermProspectingManage), controllers.EnriquecerProspEstimativa)
	auth.Post("/prospeccao/listas/{id:int64}/enriquecer", can(models.PermProspectingManage), controllers.EnriquecerProspLista)
	auth.Post("/prospeccao/listas/{id:int64}/enviar/previa", can(models.PermProspectingManage), controllers.EnviarProspPrevia)
	auth.Post("/prospeccao/listas/{id:int64}/enviar", can(models.PermProspectingManage), controllers.EnviarProspLista)

	// Leads: leads.view para ler, leads.edit para trabalhar. Quem não tem
	// leads.assign só alcança os próprios leads e os sem dono (regra aplicada
	// nos handlers e nos models); excluir e atribuir em massa exigem
	// leads.assign (a ação "dono" de /leads/bulk é conferida no handler).
	auth.Get("/leads", can(models.PermLeadsView), controllers.ListLeads)
	auth.Post("/leads", can(models.PermLeadsEdit), controllers.CreateLead)
	auth.Get("/leads/listas", can(models.PermLeadsView), controllers.ListLeadListas)
	auth.Post("/leads/bulk", can(models.PermLeadsEdit), controllers.BulkLeads)
	auth.Get("/leads/fila/resumo", can(models.PermLeadsEdit), controllers.FilaResumo)
	auth.Post("/leads/fila/proximo", can(models.PermLeadsEdit), controllers.FilaProximo)
	auth.Get("/leads/{id:int64}", can(models.PermLeadsView), controllers.GetLead)
	auth.Put("/leads/{id:int64}", can(models.PermLeadsEdit), controllers.UpdateLead)
	auth.Delete("/leads/{id:int64}", can(models.PermLeadsAssign), controllers.DeleteLead)
	auth.Post("/leads/{id:int64}/converter", can(models.PermLeadsEdit), controllers.ConverterLead)
	auth.Post("/leads/{id:int64}/descartar", can(models.PermLeadsEdit), controllers.DescartarLead)
	auth.Post("/leads/{id:int64}/reabrir", can(models.PermLeadsEdit), controllers.ReabrirLead)
	auth.Post("/leads/{id:int64}/resultado", can(models.PermLeadsEdit), controllers.ResultadoLead)
	auth.Post("/leads/{id:int64}/liberar", can(models.PermLeadsEdit), controllers.LiberarLead)
	auth.Get("/agenda/disponibilidade", can(models.PermLeadsEdit), controllers.AgendaDisponibilidade)

	// Bloqueios ("não contatar"): quem gera listas ou trabalha leads pode ler.
	auth.Get("/bloqueios", canAny(models.PermProspectingView, models.PermLeadsView), controllers.ListBloqueios)
	auth.Post("/bloqueios", can(models.PermProspectingManage), controllers.CreateBloqueio)
	auth.Post("/bloqueios/importar", can(models.PermProspectingManage), controllers.ImportarBloqueios)
	auth.Delete("/bloqueios/{id:int64}", can(models.PermProspectingManage), controllers.DeleteBloqueio)

	// Configurações de prospecção e motivos de perda de negócio (o diálogo de
	// perda é aberto por qualquer vendedor: a leitura só exige sessão).
	auth.Get("/settings/prospeccao", can(models.PermLeadsView), controllers.GetConfigProspeccao)
	auth.Put("/settings/prospeccao", can(models.PermProspectingManage), controllers.UpdateConfigProspeccao)
	auth.Get("/settings/motivos-perda", controllers.GetMotivosPerda)
	auth.Put("/settings/motivos-perda", can(models.PermSettingsPipelines), controllers.UpdateMotivosPerda)

	// Rotas internas da plataforma (TOKEN_INTERNO; sem rota pública no Traefik).
	interno := app.Party("/api/interno", controllers.RequireInternalToken)
	interno.Get("/uso", controllers.InternoUso)
	interno.Get("/desempenho", controllers.InternoDesempenho)
	interno.Post("/admin/senha", controllers.InternoRedefinirSenhaAdmin)

	// Formulários públicos: consumidos pelo site do cliente (sem sessão).
	app.Get("/api/public/forms/{slug:string}", controllers.GetPublicForm)
	app.Post("/api/public/forms/{slug:string}", controllers.SubmitPublicFormHandler)

	// Agendamento público: o cliente escolhe o horário sem entrar no CRM.
	app.Get("/api/public/booking/{slug:string}", controllers.GetPublicBooking)
	app.Post("/api/public/booking/{slug:string}", controllers.BookPublicSlot)

	// Pixel de abertura e redirecionador de clique: chamados pelo cliente de
	// e-mail do destinatário, portanto públicos e sem token de sessão.
	app.Get("/api/track/o/{token:string}/pixel.gif", controllers.TrackOpen)
	app.Get("/api/track/c/{token:string}", controllers.TrackClick)

	// Webhook público do Mandrill (e-mails de entrada da caixa de entrada).
	app.Post("/api/webhooks/mandrill/inbound", controllers.MandrillInboundWebhook)
	app.Head("/api/webhooks/mandrill/inbound", func(ctx iris.Context) { ctx.StatusCode(iris.StatusOK) })

	// Healthcheck para o orquestrador.
	app.Get("/health", func(ctx iris.Context) {
		ctx.JSON(iris.Map{"status": "ok", "versao": utils.Cfg.Versao, "ambiente": utils.Cfg.TenantSlug})
	})

	registerSPA(app)
}

// canAny libera a rota para quem tem ao menos uma das permissões.
func canAny(permissions ...string) iris.Handler {
	return func(ctx iris.Context) {
		claims := middleware.CurrentClaims(ctx)
		if claims == nil {
			ctx.StopWithJSON(iris.StatusUnauthorized, iris.Map{"error": "não autenticado"})
			return
		}
		for _, p := range permissions {
			if models.RoleCan(claims.Role, p) {
				ctx.Next()
				return
			}
		}
		ctx.StopWithJSON(iris.StatusForbidden, iris.Map{"error": "seu perfil não tem permissão para esta ação"})
	}
}
