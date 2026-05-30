package cassandra

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gocql/gocql"
	"github.com/rs/zerolog"
)

// Config - настройки подключения к Cassandra.
type Config struct {
	// Hosts - список хостов Cassandra.
	Hosts []string
	// Port - порт Cassandra.
	Port int
	// Username - логин для аутентификации.
	Username string
	// Password - пароль для аутентификации.
	Password string
	// Keyspace - ключевое пространство для работы.
	Keyspace string
	// LocalDC - локальный DC для балансировки нагрузки.
	LocalDC string
	// Consistency - уровень консистентности.
	Consistency string
	// ReplicationFactor - фактор репликации.
	ReplicationFactor int
	// ProtoVersion - версия протокола gocql.
	ProtoVersion int
	// ConnectTimeout - таймаут подключения.
	ConnectTimeout time.Duration
	// SocketKeepalive - keepalive сокета.
	SocketKeepalive time.Duration
	// DisableInitialHostLookup - отключает первичное обнаружение хостов.
	DisableInitialHostLookup bool
}

// SessionFactory - фабрика для gocql сессий.
type SessionFactory struct {
	// cfg - настройки.
	cfg Config
	// log - логгер.
	log *zerolog.Logger
}

// NewSessionFactory - создает фабрику сессий.
func NewSessionFactory(cfg Config, log *zerolog.Logger) *SessionFactory {
	l := log
	if l == nil {
		noop := zerolog.Nop()
		l = &noop
	}
	if cfg.Port == 0 {
		cfg.Port = 9042
	}
	if cfg.ReplicationFactor == 0 {
		cfg.ReplicationFactor = 1
	}
	if cfg.ConnectTimeout == 0 {
		cfg.ConnectTimeout = 10 * time.Second
	}
	if cfg.SocketKeepalive == 0 {
		cfg.SocketKeepalive = 1 * time.Minute
	}
	return &SessionFactory{cfg: cfg, log: l}
}

// Config - возвращает эффективные настройки.
func (f *SessionFactory) Config() Config {
	return f.cfg
}

// EnsureSchema - создает ключевое пространство и таблицы, если их нет.
func (f *SessionFactory) EnsureSchema(ctx context.Context) error {
	if err := f.ensureKeyspace(ctx); err != nil {
		return err
	}
	return f.ensureTables(ctx)
}

// ensureKeyspace - создает ключевое пространство.
func (f *SessionFactory) ensureKeyspace(ctx context.Context) error {
	session, err := f.createSession("")
	if err != nil {
		return fmt.Errorf("connect for keyspace creation: %w", err)
	}
	defer session.Close()

	replication := fmt.Sprintf("{'class': 'SimpleStrategy', 'replication_factor': %d}", f.cfg.ReplicationFactor)
	stmt := fmt.Sprintf("CREATE KEYSPACE IF NOT EXISTS %s WITH replication = %s", f.cfg.Keyspace, replication)
	return session.Query(stmt).WithContext(ctx).Exec()
}

// ensureTables - создает таблицы и индексы.
func (f *SessionFactory) ensureTables(ctx context.Context) error {
	session, err := f.createSession(f.cfg.Keyspace)
	if err != nil {
		return fmt.Errorf("connect to keyspace: %w", err)
	}
	defer session.Close()

	statements := []string{
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.task_chat (
            id uuid PRIMARY KEY,
            parent uuid,
            messages text,
            id_social_network list<text>,
            users_data list<text>,
            ava_url text,
            title text,
            data text
        )`, f.cfg.Keyspace),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.kanban_chat (
            kanban_id uuid PRIMARY KEY,
            recent_messages list<text>,
            id_social_network list<text>,
            users_data list<text>,
            ava_url text,
            title text,
            data text
        )`, f.cfg.Keyspace),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.project_chat (
            project_id uuid PRIMARY KEY,
            recent_messages list<text>,
            id_social_network list<text>,
            users_data list<text>,
            ava_url text,
            title text,
            data text
        )`, f.cfg.Keyspace),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.user_chat (
            id uuid PRIMARY KEY,
            app_user1_id uuid,
            app_user2_id uuid,
            recent_messages list<text>,
            id_social_network list<text>,
            user1_data text,
            user2_data text,
            ava_url text,
            title text,
            data text
        )`, f.cfg.Keyspace),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.user_chat_by_member (
            member_user_id uuid,
            chat_id uuid,
            interlocutor_user_id uuid,
            interlocutor_data text,
            PRIMARY KEY ((member_user_id), chat_id)
        )`, f.cfg.Keyspace),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.user_profile_by_id (
            user_id uuid PRIMARY KEY,
            display_name text,
            avatar_url text,
            email text,
            safe_mode boolean,
            updated_at timestamp
        )`, f.cfg.Keyspace),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.project_chat_messages (
            chat_id uuid,
            edited_at timestamp,
            id uuid,
            sender_id uuid,
            sender_data text,
            content text,
            content_moderated text,
            moderation_status text,
            status text,
            PRIMARY KEY ((chat_id), edited_at, id)
        ) WITH CLUSTERING ORDER BY (edited_at DESC, id DESC)`, f.cfg.Keyspace),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.user_chat_messages (
            chat_id uuid,
            edited_at timestamp,
            id uuid,
            sender_id uuid,
            sender_data text,
            content text,
            content_moderated text,
            moderation_status text,
            status text,
            PRIMARY KEY ((chat_id), edited_at, id)
        ) WITH CLUSTERING ORDER BY (edited_at DESC, id DESC)`, f.cfg.Keyspace),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.kanban_chat_messages (
            chat_id uuid,
            edited_at timestamp,
            id uuid,
            sender_id uuid,
            sender_data text,
            content text,
            content_moderated text,
            moderation_status text,
            status text,
            PRIMARY KEY ((chat_id), edited_at, id)
        ) WITH CLUSTERING ORDER BY (edited_at DESC, id DESC)`, f.cfg.Keyspace),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.task_chat_messages (
            chat_id uuid,
            edited_at timestamp,
            id uuid,
            sender_id uuid,
            sender_data text,
            content text,
            content_moderated text,
            moderation_status text,
            status text,
            PRIMARY KEY ((chat_id), edited_at, id)
        ) WITH CLUSTERING ORDER BY (edited_at DESC, id DESC)`, f.cfg.Keyspace),
	}

	for _, stmt := range statements {
		// Выполняем каждое выражение.
		if err := session.Query(trimWhitespace(stmt)).WithContext(ctx).Exec(); err != nil {
			return fmt.Errorf("executing schema statement: %w", err)
		}
	}

	indexes := []string{
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS ON %s.project_chat_messages (sender_id)`, f.cfg.Keyspace),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS ON %s.user_chat_messages (sender_id)`, f.cfg.Keyspace),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS ON %s.kanban_chat_messages (sender_id)`, f.cfg.Keyspace),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS ON %s.task_chat_messages (sender_id)`, f.cfg.Keyspace),
	}

	for _, stmt := range indexes {
		// Создаем индексы.
		if err := session.Query(stmt).WithContext(ctx).Exec(); err != nil {
			return fmt.Errorf("executing index statement: %w", err)
		}
	}

	optionalAlters := []string{
		fmt.Sprintf(`ALTER TABLE %s.project_chat_messages ADD content_moderated text`, f.cfg.Keyspace),
		fmt.Sprintf(`ALTER TABLE %s.project_chat_messages ADD moderation_status text`, f.cfg.Keyspace),
		fmt.Sprintf(`ALTER TABLE %s.user_chat_messages ADD content_moderated text`, f.cfg.Keyspace),
		fmt.Sprintf(`ALTER TABLE %s.user_chat_messages ADD moderation_status text`, f.cfg.Keyspace),
		fmt.Sprintf(`ALTER TABLE %s.kanban_chat_messages ADD content_moderated text`, f.cfg.Keyspace),
		fmt.Sprintf(`ALTER TABLE %s.kanban_chat_messages ADD moderation_status text`, f.cfg.Keyspace),
		fmt.Sprintf(`ALTER TABLE %s.task_chat_messages ADD content_moderated text`, f.cfg.Keyspace),
		fmt.Sprintf(`ALTER TABLE %s.task_chat_messages ADD moderation_status text`, f.cfg.Keyspace),
	}

	for _, stmt := range optionalAlters {
		if err := session.Query(stmt).WithContext(ctx).Exec(); err != nil {
			lower := strings.ToLower(err.Error())
			if strings.Contains(lower, "already exists") || strings.Contains(lower, "conflicts with an existing column") {
				continue
			}
			return fmt.Errorf("executing alter statement: %w", err)
		}
	}

	for _, stmt := range schemaCommentStatements(f.cfg.Keyspace) {
		if err := session.Query(stmt).WithContext(ctx).Exec(); err != nil {
			return fmt.Errorf("executing comment statement: %w", err)
		}
	}

	return nil
}

// NewSession - возвращает сессию с настроенным ключевым пространством.
func (f *SessionFactory) NewSession() (*gocql.Session, error) {
	return f.createSession(f.cfg.Keyspace)
}

// createSession - создает сессию для указанного ключевого пространства.
func (f *SessionFactory) createSession(keyspace string) (*gocql.Session, error) {
	cluster := gocql.NewCluster(f.cfg.Hosts...)
	// Основные настройки подключения.
	if f.cfg.Port != 0 {
		cluster.Port = f.cfg.Port
	}
	if keyspace != "" {
		cluster.Keyspace = keyspace
	}
	if f.cfg.Username != "" {
		cluster.Authenticator = gocql.PasswordAuthenticator{
			Username: f.cfg.Username,
			Password: f.cfg.Password,
		}
	}
	if f.cfg.LocalDC != "" {
		cluster.PoolConfig.HostSelectionPolicy = gocql.DCAwareRoundRobinPolicy(f.cfg.LocalDC)
	}
	if f.cfg.Consistency != "" {
		if c, err := parseConsistency(f.cfg.Consistency); err == nil {
			cluster.Consistency = c
		} else {
			f.log.Warn().Err(err).Str("consistency", f.cfg.Consistency).Msg("falling back to default consistency")
		}
	}
	if f.cfg.ProtoVersion != 0 {
		cluster.ProtoVersion = f.cfg.ProtoVersion
	}
	cluster.Timeout = f.cfg.ConnectTimeout
	cluster.SocketKeepalive = f.cfg.SocketKeepalive
	cluster.DisableInitialHostLookup = f.cfg.DisableInitialHostLookup
	return cluster.CreateSession()
}

// parseConsistency - преобразует строку консистентности.
func parseConsistency(val string) (gocql.Consistency, error) {
	if val == "" {
		return gocql.Quorum, nil
	}
	c, err := gocql.ParseConsistencyWrapper(strings.ToUpper(val))
	if err != nil {
		return gocql.Any, fmt.Errorf("invalid consistency level: %s", val)
	}
	return c, nil
}

// trimWhitespace - убирает лишние пробелы в CQL.
func trimWhitespace(in string) string {
	lines := strings.Split(in, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return strings.Join(out, " ")
}

func schemaCommentStatements(keyspace string) []string {
	specs := []struct {
		table   string
		comment string
	}{
		{
			table:   "task_chat",
			comment: "Legacy task-scoped chat container row with cached metadata used by older integrations.",
		},
		{
			table:   "kanban_chat",
			comment: "Legacy board-scoped chat container row with cached metadata and recent message snapshot.",
		},
		{
			table:   "project_chat",
			comment: "Legacy project-scoped chat container row with cached metadata and recent message snapshot.",
		},
		{
			table:   "user_chat",
			comment: "Legacy direct user-to-user chat container row with participant metadata and recent message snapshot.",
		},
		{
			table:   "user_chat_by_member",
			comment: "Lookup table that lists direct chats available to a member together with cached interlocutor metadata.",
		},
		{
			table:   "user_profile_by_id",
			comment: "Locally cached user profile copied from user-service and used to hydrate senders, members, and interlocutors.",
		},
		{
			table:   "project_chat_messages",
			comment: "Append-only project chat message history ordered by latest edited timestamp for websocket and API reads.",
		},
		{
			table:   "user_chat_messages",
			comment: "Append-only direct chat message history ordered by latest edited timestamp for websocket and API reads.",
		},
		{
			table:   "kanban_chat_messages",
			comment: "Append-only board chat message history ordered by latest edited timestamp for websocket and API reads.",
		},
		{
			table:   "task_chat_messages",
			comment: "Append-only task chat message history ordered by latest edited timestamp for websocket and API reads.",
		},
	}

	statements := make([]string, 0, len(specs))
	for _, spec := range specs {
		statements = append(
			statements,
			fmt.Sprintf(
				"ALTER TABLE %s.%s WITH comment = %s",
				keyspace,
				spec.table,
				quoteCQLString(spec.comment),
			),
		)
	}
	return statements
}

func quoteCQLString(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}
