package wildduck

import (
	"context"
	"fmt"
	"io"
)

type AuthenticationService struct{ client *Client }

func (s *AuthenticationService) PreAuth(ctx context.Context, username, scope string, opts M) (M, error) {
	body := merge(M{"username": username, "scope": scope}, opts)
	return callPost(s.client, ctx, "/preauth", body)
}

func (s *AuthenticationService) Authenticate(ctx context.Context, username, password string, opts M) (M, error) {
	body := merge(M{"username": username, "password": password}, opts)
	return callPost(s.client, ctx, "/authenticate", body)
}

func (s *AuthenticationService) InvalidateToken(ctx context.Context) (M, error) {
	return callDelete(s.client, ctx, "/authenticate", nil)
}

func (s *AuthenticationService) ListAuthEvents(ctx context.Context, user string, query M) (M, error) {
	return callGet(s.client, ctx, fmt.Sprintf("/users/%s/authlog", pathEscape(user)), query)
}

func (s *AuthenticationService) GetAuthEvent(ctx context.Context, user, event string, query M) (M, error) {
	return callGet(s.client, ctx, fmt.Sprintf("/users/%s/authlog/%s", pathEscape(user), pathEscape(event)), query)
}

type UsersService struct{ client *Client }

func (s *UsersService) List(ctx context.Context, query M) (M, error) {
	return callGet(s.client, ctx, "/users", query)
}

func (s *UsersService) Create(ctx context.Context, payload M) (M, error) {
	return callPost(s.client, ctx, "/users", payload)
}

func (s *UsersService) Resolve(ctx context.Context, username string, query M) (M, error) {
	return callGet(s.client, ctx, fmt.Sprintf("/users/resolve/%s", pathEscape(username)), query)
}

func (s *UsersService) Get(ctx context.Context, userID string, query M) (M, error) {
	return callGet(s.client, ctx, fmt.Sprintf("/users/%s", pathEscape(userID)), query)
}

func (s *UsersService) Update(ctx context.Context, userID string, payload M) (M, error) {
	return callPut(s.client, ctx, fmt.Sprintf("/users/%s", pathEscape(userID)), payload)
}

func (s *UsersService) Delete(ctx context.Context, userID string, query M) (M, error) {
	return callDelete(s.client, ctx, fmt.Sprintf("/users/%s", pathEscape(userID)), query)
}

func (s *UsersService) Logout(ctx context.Context, userID string, payload M) (M, error) {
	return callPut(s.client, ctx, fmt.Sprintf("/users/%s/logout", pathEscape(userID)), payload)
}

func (s *UsersService) RecalculateQuota(ctx context.Context, userID string, payload M) (M, error) {
	if userID == "" {
		userID = "me"
	}
	return callPost(s.client, ctx, fmt.Sprintf("/users/%s/quota/reset", pathEscape(userID)), payload)
}

func (s *UsersService) RecalculateAllQuota(ctx context.Context, payload M) (M, error) {
	return callPost(s.client, ctx, "/quota/reset", payload)
}

func (s *UsersService) ResetPassword(ctx context.Context, userID string, payload M) (M, error) {
	if userID == "" {
		userID = "me"
	}
	return callPost(s.client, ctx, fmt.Sprintf("/users/%s/password/reset", pathEscape(userID)), payload)
}

func (s *UsersService) GetRecoveryInfo(ctx context.Context, userID string, query M) (M, error) {
	return callGet(s.client, ctx, fmt.Sprintf("/users/%s/restore", pathEscape(userID)), query)
}

func (s *UsersService) CancelDeletion(ctx context.Context, userID string, payload M) (M, error) {
	return callPost(s.client, ctx, fmt.Sprintf("/users/%s/restore", pathEscape(userID)), payload)
}

func (s *UsersService) ChangeStreamURL(userID string, query M) (string, error) {
	return s.client.url(fmt.Sprintf("/users/%s/updates", pathEscape(userID)), query)
}

type AddressesService struct{ client *Client }

func (s *AddressesService) List(ctx context.Context, query M) (M, error) {
	return callGet(s.client, ctx, "/addresses", query)
}

func (s *AddressesService) Create(ctx context.Context, userID string, payload M) (M, error) {
	return callPost(s.client, ctx, fmt.Sprintf("/users/%s/addresses", pathEscape(userID)), payload)
}

func (s *AddressesService) ListForUser(ctx context.Context, userID string, query M) (M, error) {
	return callGet(s.client, ctx, fmt.Sprintf("/users/%s/addresses", pathEscape(userID)), query)
}

func (s *AddressesService) Get(ctx context.Context, userID, addressID string, query M) (M, error) {
	return callGet(s.client, ctx, fmt.Sprintf("/users/%s/addresses/%s", pathEscape(userID), pathEscape(addressID)), query)
}

func (s *AddressesService) Delete(ctx context.Context, userID, addressID string, query M) (M, error) {
	return callDelete(s.client, ctx, fmt.Sprintf("/users/%s/addresses/%s", pathEscape(userID), pathEscape(addressID)), query)
}

func (s *AddressesService) Update(ctx context.Context, userID, addressID string, payload M) (M, error) {
	return callPut(s.client, ctx, fmt.Sprintf("/users/%s/addresses/%s", pathEscape(userID), pathEscape(addressID)), payload)
}

func (s *AddressesService) ListRegister(ctx context.Context, userID string, query M) (M, error) {
	return callGet(s.client, ctx, fmt.Sprintf("/users/%s/addressregister", pathEscape(userID)), query)
}

func (s *AddressesService) CreateForwarded(ctx context.Context, payload M) (M, error) {
	return callPost(s.client, ctx, "/addresses/forwarded", payload)
}

func (s *AddressesService) UpdateForwarded(ctx context.Context, addressID string, payload M) (M, error) {
	return callPut(s.client, ctx, fmt.Sprintf("/addresses/forwarded/%s", pathEscape(addressID)), payload)
}

func (s *AddressesService) DeleteForwarded(ctx context.Context, addressID string, query M) (M, error) {
	return callDelete(s.client, ctx, fmt.Sprintf("/addresses/forwarded/%s", pathEscape(addressID)), query)
}

func (s *AddressesService) GetForwarded(ctx context.Context, addressID string, query M) (M, error) {
	return callGet(s.client, ctx, fmt.Sprintf("/addresses/forwarded/%s", pathEscape(addressID)), query)
}

func (s *AddressesService) RenameDomain(ctx context.Context, payload M) (M, error) {
	return callPut(s.client, ctx, "/addresses/renameDomain", payload)
}

func (s *AddressesService) Resolve(ctx context.Context, address string, query M) (M, error) {
	return callGet(s.client, ctx, fmt.Sprintf("/addresses/resolve/%s", pathEscape(address)), query)
}

type MailboxesService struct{ client *Client }

func (s *MailboxesService) List(ctx context.Context, userID string, query M) (M, error) {
	return callGet(s.client, ctx, fmt.Sprintf("/users/%s/mailboxes", pathEscape(userID)), query)
}

func (s *MailboxesService) Create(ctx context.Context, userID string, payload M) (M, error) {
	return callPost(s.client, ctx, fmt.Sprintf("/users/%s/mailboxes", pathEscape(userID)), payload)
}

func (s *MailboxesService) Get(ctx context.Context, userID, mailboxID string, query M) (M, error) {
	return callGet(s.client, ctx, fmt.Sprintf("/users/%s/mailboxes/%s", pathEscape(userID), pathEscape(mailboxID)), query)
}

func (s *MailboxesService) Update(ctx context.Context, userID, mailboxID string, payload M) (M, error) {
	return callPut(s.client, ctx, fmt.Sprintf("/users/%s/mailboxes/%s", pathEscape(userID), pathEscape(mailboxID)), payload)
}

func (s *MailboxesService) Delete(ctx context.Context, userID, mailboxID string, query M) (M, error) {
	return callDelete(s.client, ctx, fmt.Sprintf("/users/%s/mailboxes/%s", pathEscape(userID), pathEscape(mailboxID)), query)
}

type MessagesService struct{ client *Client }

func (s *MessagesService) List(ctx context.Context, userID, mailboxID string, query M) (M, error) {
	return callGet(s.client, ctx, fmt.Sprintf("/users/%s/mailboxes/%s/messages", pathEscape(userID), pathEscape(mailboxID)), query)
}

func (s *MessagesService) UpdateMany(ctx context.Context, userID, mailboxID string, payload M) (M, error) {
	return callPut(s.client, ctx, fmt.Sprintf("/users/%s/mailboxes/%s/messages", pathEscape(userID), pathEscape(mailboxID)), payload)
}

func (s *MessagesService) DeleteMany(ctx context.Context, userID, mailboxID string, query M) (M, error) {
	return callDelete(s.client, ctx, fmt.Sprintf("/users/%s/mailboxes/%s/messages", pathEscape(userID), pathEscape(mailboxID)), query)
}

func (s *MessagesService) Upload(ctx context.Context, userID, mailboxID string, payload M) (M, error) {
	return callPost(s.client, ctx, fmt.Sprintf("/users/%s/mailboxes/%s/messages", pathEscape(userID), pathEscape(mailboxID)), payload)
}

func (s *MessagesService) Search(ctx context.Context, userID string, query M) (M, error) {
	return callGet(s.client, ctx, fmt.Sprintf("/users/%s/search", pathEscape(userID)), query)
}

func (s *MessagesService) SearchAndUpdate(ctx context.Context, userID string, payload M) (M, error) {
	return callPost(s.client, ctx, fmt.Sprintf("/users/%s/search", pathEscape(userID)), payload)
}

func (s *MessagesService) Get(ctx context.Context, userID, mailboxID string, messageID int, query M) (M, error) {
	return callGet(s.client, ctx, fmt.Sprintf("/users/%s/mailboxes/%s/messages/%d", pathEscape(userID), pathEscape(mailboxID), messageID), query)
}

func (s *MessagesService) Update(ctx context.Context, userID, mailboxID, messageID string, payload M) (M, error) {
	return callPut(s.client, ctx, fmt.Sprintf("/users/%s/mailboxes/%s/messages/%s", pathEscape(userID), pathEscape(mailboxID), pathEscape(messageID)), payload)
}

func (s *MessagesService) Delete(ctx context.Context, userID, mailboxID string, messageID int, query M) (M, error) {
	return callDelete(s.client, ctx, fmt.Sprintf("/users/%s/mailboxes/%s/messages/%d", pathEscape(userID), pathEscape(mailboxID), messageID), query)
}

func (s *MessagesService) Source(ctx context.Context, userID, mailboxID string, messageID int, query M) ([]byte, error) {
	return s.client.doBytes(ctx, httpMethodGet, fmt.Sprintf("/users/%s/mailboxes/%s/messages/%d/message.eml", pathEscape(userID), pathEscape(mailboxID), messageID), query, nil)
}

func (s *MessagesService) SourceStream(ctx context.Context, userID, mailboxID string, messageID int, query M) (io.ReadCloser, error) {
	return s.client.doStream(ctx, httpMethodGet, fmt.Sprintf("/users/%s/mailboxes/%s/messages/%d/message.eml", pathEscape(userID), pathEscape(mailboxID), messageID), query, nil)
}

func (s *MessagesService) Attachment(ctx context.Context, userID, mailboxID string, messageID int, attachmentID string, sendAsString bool) ([]byte, error) {
	query := M{}
	if sendAsString {
		query["sendAsString"] = true
	}
	return s.client.doBytes(ctx, httpMethodGet, fmt.Sprintf("/users/%s/mailboxes/%s/messages/%d/attachments/%s", pathEscape(userID), pathEscape(mailboxID), messageID, pathEscape(attachmentID)), query, nil)
}

func (s *MessagesService) AttachmentStream(ctx context.Context, userID, mailboxID string, messageID int, attachmentID string, sendAsString bool) (io.ReadCloser, error) {
	query := M{}
	if sendAsString {
		query["sendAsString"] = true
	}
	return s.client.doStream(ctx, httpMethodGet, fmt.Sprintf("/users/%s/mailboxes/%s/messages/%d/attachments/%s", pathEscape(userID), pathEscape(mailboxID), messageID, pathEscape(attachmentID)), query, nil)
}

func (s *MessagesService) Forward(ctx context.Context, userID, mailboxID string, messageID int, payload M) (M, error) {
	return callPost(s.client, ctx, fmt.Sprintf("/users/%s/mailboxes/%s/messages/%d/forward", pathEscape(userID), pathEscape(mailboxID), messageID), payload)
}

func (s *MessagesService) SubmitDraft(ctx context.Context, userID, mailboxID string, messageID int, payload M) (M, error) {
	return callPost(s.client, ctx, fmt.Sprintf("/users/%s/mailboxes/%s/messages/%d/submit", pathEscape(userID), pathEscape(mailboxID), messageID), payload)
}

func (s *MessagesService) DeleteOutbound(ctx context.Context, userID, queueID string, query M) (M, error) {
	return callDelete(s.client, ctx, fmt.Sprintf("/users/%s/outbound/%s", pathEscape(userID), pathEscape(queueID)), query)
}

type SubmissionService struct{ client *Client }

func (s *SubmissionService) Submit(ctx context.Context, userID string, payload M) (M, error) {
	return callPost(s.client, ctx, fmt.Sprintf("/users/%s/submit", pathEscape(userID)), payload)
}

type FiltersService struct{ client *Client }

func (s *FiltersService) ListAll(ctx context.Context, query M) (M, error) {
	return callGet(s.client, ctx, "/filters", query)
}

func (s *FiltersService) ListForUser(ctx context.Context, userID string, query M) (M, error) {
	return callGet(s.client, ctx, fmt.Sprintf("/users/%s/filters", pathEscape(userID)), query)
}

func (s *FiltersService) Create(ctx context.Context, userID string, payload M) (M, error) {
	return callPost(s.client, ctx, fmt.Sprintf("/users/%s/filters", pathEscape(userID)), payload)
}

func (s *FiltersService) Get(ctx context.Context, userID, filterID string, query M) (M, error) {
	return callGet(s.client, ctx, fmt.Sprintf("/users/%s/filters/%s", pathEscape(userID), pathEscape(filterID)), query)
}

func (s *FiltersService) Delete(ctx context.Context, userID, filterID string, query M) (M, error) {
	return callDelete(s.client, ctx, fmt.Sprintf("/users/%s/filters/%s", pathEscape(userID), pathEscape(filterID)), query)
}

func (s *FiltersService) Update(ctx context.Context, userID, filterID string, payload M) (M, error) {
	return callPut(s.client, ctx, fmt.Sprintf("/users/%s/filters/%s", pathEscape(userID), pathEscape(filterID)), payload)
}

type AutorepliesService struct{ client *Client }

func (s *AutorepliesService) Get(ctx context.Context, userID string, query M) (M, error) {
	return callGet(s.client, ctx, fmt.Sprintf("/users/%s/autoreply", pathEscape(userID)), query)
}

func (s *AutorepliesService) Update(ctx context.Context, userID string, payload M) (M, error) {
	return callPut(s.client, ctx, fmt.Sprintf("/users/%s/autoreply", pathEscape(userID)), payload)
}

func (s *AutorepliesService) Delete(ctx context.Context, userID string, query M) (M, error) {
	return callDelete(s.client, ctx, fmt.Sprintf("/users/%s/autoreply", pathEscape(userID)), query)
}

const httpMethodGet = "GET"

func callGet(c *Client, ctx context.Context, endpoint string, query M) (M, error) {
	var out M
	err := c.get(ctx, endpoint, query, &out)
	return out, err
}

func callPost(c *Client, ctx context.Context, endpoint string, body any) (M, error) {
	var out M
	err := c.post(ctx, endpoint, nonNil(body), &out)
	return out, err
}

func callPut(c *Client, ctx context.Context, endpoint string, body any) (M, error) {
	var out M
	err := c.put(ctx, endpoint, nonNil(body), &out)
	return out, err
}

func callDelete(c *Client, ctx context.Context, endpoint string, query M) (M, error) {
	var out M
	err := c.delete(ctx, endpoint, query, &out)
	return out, err
}

func merge(base, extra M) M {
	for key, value := range extra {
		base[key] = value
	}
	return base
}

func nonNil(value any) any {
	if value == nil {
		return M{}
	}
	return value
}
