package domain

type InboxFilter string

const (
	InboxAll    InboxFilter = "semua"
	InboxUnread InboxFilter = "belum-dibaca"
	InboxUrgent InboxFilter = "mendesak"
)

const (
	InboxPageSize   = 20
	InboxFetchLimit = InboxPageSize + 1
)

func ParseInboxFilter(raw string) InboxFilter {
	filter := InboxFilter(raw)
	if filter == InboxUnread || filter == InboxUrgent {
		return filter
	}
	return InboxAll
}

func (f InboxFilter) IsUnreadOnly() bool {
	return f == InboxUnread
}

func (f InboxFilter) IsUrgentOnly() bool {
	return f == InboxUrgent
}

func HasMoreInbox(fetched int) bool {
	return fetched > InboxPageSize
}
