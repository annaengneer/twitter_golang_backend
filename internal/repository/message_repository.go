package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type MessageRepository struct {
	conn *pgx.Conn
}

type MessageGroup struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	CreatedBy int       `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

type Message struct {
	ID        int       `json:"id"`
	GroupID   int       `json:"group_id"`
	UserID    int       `json:"user_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

func NewMessageRepository(conn *pgx.Conn) *MessageRepository {
	return &MessageRepository{
		conn: conn,
	}
}

func (r *MessageRepository) CreateGroup(ctx context.Context, name string, createdBy int, memberIDs []int) (MessageGroup, error) {
	tx, err := r.conn.Begin(ctx)
	if err != nil {
		return MessageGroup{}, err
	}
	defer tx.Rollback(ctx)

	var group MessageGroup
	err = tx.QueryRow(
		ctx,
		`
		INSERT INTO message_groups (name, created_by)
		VALUES ($1, $2)
		RETURNING id, name, created_by, created_at
		`,
		name,
		createdBy,
	).Scan(&group.ID, &group.Name, &group.CreatedBy, &group.CreatedAt)
	if err != nil {
		return MessageGroup{}, err
	}

	for _, memberID := range memberIDs {
		_, err := tx.Exec(
			ctx,
			`
			INSERT INTO message_group_members (group_id, user_id)
			VALUES ($1, $2)
			ON CONFLICT (group_id, user_id) DO NOTHING
			`,
			group.ID,
			memberID,
		)
		if err != nil {
			return MessageGroup{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return MessageGroup{}, err
	}

	return group, nil
}

func (r *MessageRepository) FindGroupByID(ctx context.Context, id int) (MessageGroup, error) {
	var group MessageGroup
	err := r.conn.QueryRow(
		ctx,
		"SELECT id, name, created_by, created_at FROM message_groups WHERE id = $1",
		id,
	).Scan(&group.ID, &group.Name, &group.CreatedBy, &group.CreatedAt)
	return group, err
}

func (r *MessageRepository) IsGroupMember(ctx context.Context, groupID int, userID int) (bool, error) {
	var exists bool
	err := r.conn.QueryRow(
		ctx,
		"SELECT EXISTS(SELECT 1 FROM message_group_members WHERE group_id = $1 AND user_id = $2)",
		groupID,
		userID,
	).Scan(&exists)
	return exists, err
}

func (r *MessageRepository) ListGroupsByUserID(ctx context.Context, userID int, limit int, offset int) ([]MessageGroup, error) {
	rows, err := r.conn.Query(
		ctx,
		`
		SELECT g.id, g.name, g.created_by, g.created_at
		FROM message_groups g
		INNER JOIN message_group_members m ON m.group_id = g.id
		WHERE m.user_id = $1
		ORDER BY g.created_at DESC, g.id DESC
		LIMIT $2 OFFSET $3
		`,
		userID,
		limit,
		offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups := make([]MessageGroup, 0)
	for rows.Next() {
		var group MessageGroup
		if err := rows.Scan(&group.ID, &group.Name, &group.CreatedBy, &group.CreatedAt); err != nil {
			return nil, err
		}

		groups = append(groups, group)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return groups, nil
}

func (r *MessageRepository) CountGroupsByUserID(ctx context.Context, userID int) (int, error) {
	var count int
	err := r.conn.QueryRow(
		ctx,
		"SELECT COUNT(*) FROM message_group_members WHERE user_id = $1",
		userID,
	).Scan(&count)
	return count, err
}

func (r *MessageRepository) CreateMessage(ctx context.Context, groupID int, userID int, body string) (Message, error) {
	var message Message
	err := r.conn.QueryRow(
		ctx,
		`
		INSERT INTO messages (group_id, user_id, body)
		VALUES ($1, $2, $3)
		RETURNING id, group_id, user_id, body, created_at
		`,
		groupID,
		userID,
		body,
	).Scan(&message.ID, &message.GroupID, &message.UserID, &message.Body, &message.CreatedAt)
	return message, err
}

func (r *MessageRepository) ListMessagesByGroupID(ctx context.Context, groupID int, limit int, offset int) ([]Message, error) {
	rows, err := r.conn.Query(
		ctx,
		`
		SELECT id, group_id, user_id, body, created_at
		FROM messages
		WHERE group_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2 OFFSET $3
		`,
		groupID,
		limit,
		offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := make([]Message, 0)
	for rows.Next() {
		var message Message
		if err := rows.Scan(&message.ID, &message.GroupID, &message.UserID, &message.Body, &message.CreatedAt); err != nil {
			return nil, err
		}

		messages = append(messages, message)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return messages, nil
}

func (r *MessageRepository) CountMessagesByGroupID(ctx context.Context, groupID int) (int, error) {
	var count int
	err := r.conn.QueryRow(ctx, "SELECT COUNT(*) FROM messages WHERE group_id = $1", groupID).Scan(&count)
	return count, err
}
