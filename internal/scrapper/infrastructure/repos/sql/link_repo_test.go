package sql_test

import (
	"errors"
	"testing"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

func equalSlices(a []string, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	m := make(map[string]int)
	for _, v := range a {
		m[v]++
	}
	for _, v := range b {
		if m[v] == 0 {
			return false
		}
		m[v]--
	}
	return true
}

func TestLinkRepo_AddLink(t *testing.T) {
	f := prepare(t, "SQL")
	defer f.close()

	err := f.repo.ChatRepo.CreateChat(f.ctx, 123)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}

	tags := []string{"1", "2", "3"}
	filters := []string{"f1", "f2"}
	url := "https://test.ru"
	link, err := f.repo.LinkRepo.AddLink(f.ctx, 123, url, tags, filters)
	if err != nil {
		t.Fatalf("AddLink failed: %v", err)
	}

	if link.URL != url {
		t.Errorf("AddLink URL want: %v, got: %v", url, link.URL)
	}
	if !equalSlices(link.Tags, tags) {
		t.Errorf("AddLink Tags want: %v, got: %v", tags, link.Tags)
	}
	if !equalSlices(link.Filters, filters) {
		t.Errorf("AddLink Filters want: %v, got: %v", filters, link.Filters)
	}
}

func TestLinkRepo_AddLinkWithoutChat(t *testing.T) {
	f := prepare(t, "SQL")
	defer f.close()

	_, err := f.repo.LinkRepo.AddLink(f.ctx, 123, "https://test.ru", nil, nil)
	if !errors.Is(err, domain.ErrChatNotFound) {
		t.Errorf("AddLink ChatNotFound want: %v, got: %v", domain.ErrChatNotFound, err)
	}
}

func TestLinkRepo_AddLinkDuplicate(t *testing.T) {
	f := prepare(t, "SQL")
	defer f.close()

	err := f.repo.ChatRepo.CreateChat(f.ctx, 123)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}

	tags := []string{"1", "2", "3"}
	filters := []string{"f1", "f2"}
	url := "https://test.ru"
	_, err = f.repo.LinkRepo.AddLink(f.ctx, 123, url, tags, filters)
	if err != nil {
		t.Fatalf("AddLink failed: %v", err)
	}
	_, err = f.repo.LinkRepo.AddLink(f.ctx, 123, url, nil, nil)
	if !errors.Is(err, domain.ErrLinkAlreadyExists) {
		t.Errorf("AddLink LinkAlreadyExists want: %v, got: %v", domain.ErrLinkAlreadyExists, err)
	}

	links, err := f.repo.LinkRepo.GetLinks(f.ctx, 123)
	if err != nil {
		t.Fatalf("GetLinks failed: %v", err)
	}

	if !equalSlices(tags, links[0].Tags) {
		t.Errorf("AddLink Tags want: %v, got: %v", tags, links[0].Tags)
	}
	if !equalSlices(links[0].Filters, filters) {
		t.Errorf("AddLink Filters want: %v, got: %v", filters, links[0].Filters)
	}
}

func TestLinkRepo_RemoveLink(t *testing.T) {
	f := prepare(t, "SQL")
	defer f.close()

	err := f.repo.ChatRepo.CreateChat(f.ctx, 123)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}

	tags := []string{"1", "2", "3"}
	filters := []string{"f1", "f2"}
	url := "https://test.ru"
	_, err = f.repo.LinkRepo.AddLink(f.ctx, 123, url, tags, filters)
	if err != nil {
		t.Fatalf("AddLink failed: %v", err)
	}
	err = f.repo.LinkRepo.RemoveLink(f.ctx, 123, url)
	if err != nil {
		t.Fatalf("RemoveLink failed: %v", err)
	}
	links, err := f.repo.LinkRepo.GetLinks(f.ctx, 123)
	if err != nil {
		t.Fatalf("GetLinks failed: %v", err)
	}

	if len(links) != 0 {
		t.Errorf("GetLinks want: %v, got: %v", 0, len(links))
	}
}

func TestLinkRepo_GetLinks(t *testing.T) {
	f := prepare(t, "SQL")
	defer f.close()

	err := f.repo.ChatRepo.CreateChat(f.ctx, 123)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}
	tags := []string{"1", "2", "3"}
	filters := []string{"f1", "f2"}
	url := "https://test.ru"
	_, err = f.repo.LinkRepo.AddLink(f.ctx, 123, url, tags, filters)
	if err != nil {
		t.Fatalf("AddLink failed: %v", err)
	}
	links, err := f.repo.LinkRepo.GetLinks(f.ctx, 123)
	if err != nil {
		t.Fatalf("GetLinks failed: %v", err)
	}

	if len(links) != 1 {
		t.Errorf("GetLinks want: %v, got: %v", 1, len(links))
	}
	if !equalSlices(tags, links[0].Tags) {
		t.Errorf("AddLink Tags want: %v, got: %v", tags, links[0].Tags)
	}
	if !equalSlices(links[0].Filters, filters) {
		t.Errorf("AddLink Filters want: %v, got: %v", filters, links[0].Filters)
	}
	if links[0].URL != url {
		t.Errorf("AddLink URL want: %v, got: %v", url, links[0].URL)
	}
}

func TestLinkRepo_GetLinksWithoutLinks(t *testing.T) {
	f := prepare(t, "SQL")
	defer f.close()

	err := f.repo.ChatRepo.CreateChat(f.ctx, 123)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}
	links, err := f.repo.LinkRepo.GetLinks(f.ctx, 123)
	if err != nil {
		t.Fatalf("GetLinks failed: %v", err)
	}

	if len(links) != 0 {
		t.Errorf("GetLinks want: %v, got: %v", 0, len(links))
	}
}

func TestLinkRepo_GetLinksBatchDifferentLinks(t *testing.T) {
	f := prepare(t, "SQL")
	defer f.close()

	err := f.repo.ChatRepo.CreateChat(f.ctx, 123)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}
	err = f.repo.ChatRepo.CreateChat(f.ctx, 321)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}
	tags1 := []string{"1", "2", "3"}
	filters1 := []string{"f1", "f2"}
	url1 := "https://test1.ru"
	_, err = f.repo.LinkRepo.AddLink(f.ctx, 123, url1, tags1, filters1)
	if err != nil {
		t.Fatalf("AddLink failed: %v", err)
	}
	tags2 := []string{"10", "20", "30"}
	filters2 := []string{"f10", "f20"}
	url2 := "https://test2.ru"
	_, err = f.repo.LinkRepo.AddLink(f.ctx, 321, url2, tags2, filters2)
	if err != nil {
		t.Fatalf("AddLink failed: %v", err)
	}
	links, err := f.repo.LinkRepo.GetLinksBatch(f.ctx, 5, 0)
	if err != nil {
		t.Fatalf("GetAllLinks failed: %v", err)
	}

	if len(links) != 2 {
		t.Errorf("GetAllLinks want: %v, got: %v", 2, len(links))
	}
	if links[0].URL != url1 {
		t.Errorf("GetAllLinks URL want: %v, got: %v", url1, links[0].URL)
	}
	if links[1].URL != url2 {
		t.Errorf("GetAllLinks URL want: %v, got: %v", url2, links[1].URL)
	}
}

func TestLinkRepo_GetLinksBatchSameLinks(t *testing.T) {
	f := prepare(t, "SQL")
	defer f.close()

	err := f.repo.ChatRepo.CreateChat(f.ctx, 123)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}
	err = f.repo.ChatRepo.CreateChat(f.ctx, 321)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}
	tags1 := []string{"1", "2", "3"}
	filters1 := []string{"f1", "f2"}
	url := "https://test1.ru"
	_, err = f.repo.LinkRepo.AddLink(f.ctx, 123, url, tags1, filters1)
	if err != nil {
		t.Fatalf("AddLink failed: %v", err)
	}
	tags2 := []string{"10", "20", "30"}
	filters2 := []string{"f10", "f20"}
	_, err = f.repo.LinkRepo.AddLink(f.ctx, 321, url, tags2, filters2)
	if err != nil {
		t.Fatalf("AddLink failed: %v", err)
	}
	links, err := f.repo.LinkRepo.GetLinksBatch(f.ctx, 5, 0)
	if err != nil {
		t.Fatalf("GetAllLinks failed: %v", err)
	}

	if len(links) != 1 {
		t.Errorf("GetAllLinks want: %v, got: %v", 1, len(links))
	}
	if links[0].URL != url {
		t.Errorf("GetAllLinks URL want: %v, got: %v", url, links[0].URL)
	}
}

func TestLinkRepo_UpdateLastChecked(t *testing.T) {
	f := prepare(t, "SQL")
	defer f.close()

	err := f.repo.ChatRepo.CreateChat(f.ctx, 123)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}
	tags := []string{"1", "2", "3"}
	filters := []string{"f1", "f2"}
	url := "https://test.ru"
	_, err = f.repo.LinkRepo.AddLink(f.ctx, 123, url, tags, filters)
	if err != nil {
		t.Fatalf("AddLink failed: %v", err)
	}
	newTime := time.Date(2099, time.April, 1, 0, 0, 0, 0, time.UTC)
	err = f.repo.LinkRepo.UpdateLastChecked(f.ctx, url, newTime)
	if err != nil {
		t.Fatalf("UpdateLastChecked failed: %v", err)
	}
	links, err := f.repo.LinkRepo.GetLinksBatch(f.ctx, 5, 0)
	if err != nil {
		t.Fatalf("GetAllLinks failed: %v", err)
	}

	if links[0].LastChecked.UTC() != newTime {
		t.Errorf("UpdateLastChecked want: %v, got: %v", newTime, links[0].LastChecked)
	}
}

func TestLinkRepo_GetChatsByLink(t *testing.T) {
	f := prepare(t, "SQL")
	defer f.close()

	err := f.repo.ChatRepo.CreateChat(f.ctx, 123)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}
	err = f.repo.ChatRepo.CreateChat(f.ctx, 321)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}
	tags := []string{"1", "2", "3"}
	filters := []string{"f1", "f2"}
	url := "https://test.ru"
	_, err = f.repo.LinkRepo.AddLink(f.ctx, 123, url, tags, filters)
	if err != nil {
		t.Fatalf("AddLink failed: %v", err)
	}
	tags2 := []string{"10", "20", "30"}
	filters2 := []string{"f10", "f20"}
	_, err = f.repo.LinkRepo.AddLink(f.ctx, 321, url, tags2, filters2)
	if err != nil {
		t.Fatalf("AddLink failed: %v", err)
	}
	chats, err := f.repo.LinkRepo.GetChatsByLink(f.ctx, url)
	if err != nil {
		t.Fatalf("GetChatsByLink failed: %v", err)
	}
	if len(chats) != 2 {
		t.Errorf("GetChatsByLink want: %v, got: %v", 2, len(chats))
	}
	if chats[0] != 123 {
		t.Errorf("GetChatsByLink want: %v, got: %v", 123, chats[0])
	}
	if chats[1] != 321 {
		t.Errorf("GetChatsByLink want: %v, got: %v", 321, chats[1])
	}
}

func TestLinkRepo_GetLinksBatchWithBatch(t *testing.T) {
	f := prepare(t, "SQL")
	defer f.close()

	err := f.repo.ChatRepo.CreateChat(f.ctx, 123)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}
	err = f.repo.ChatRepo.CreateChat(f.ctx, 321)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}

	tags := []string{"1", "2", "3"}
	filters := []string{"f1", "f2"}
	url := "https://test1.ru"
	_, err = f.repo.LinkRepo.AddLink(f.ctx, 123, url, tags, filters)
	if err != nil {
		t.Fatalf("AddLink failed: %v", err)
	}
	tags2 := []string{"10", "20", "30"}
	filters2 := []string{"f10", "f20"}
	url = "https://test2.ru"
	_, err = f.repo.LinkRepo.AddLink(f.ctx, 321, url, tags2, filters2)
	if err != nil {
		t.Fatalf("AddLink failed: %v", err)
	}
	tags3 := []string{"100", "200", "300"}
	filters3 := []string{"f100", "f200"}
	url = "https://test3.ru"
	_, err = f.repo.LinkRepo.AddLink(f.ctx, 321, url, tags3, filters3)
	if err != nil {
		t.Fatalf("AddLink failed: %v", err)
	}

	links1, err := f.repo.LinkRepo.GetLinksBatch(f.ctx, 2, 0)
	if err != nil {
		t.Fatalf("GetAllLinks failed: %v", err)
	}
	links2, err := f.repo.LinkRepo.GetLinksBatch(f.ctx, 2, 2)
	if err != nil {
		t.Fatalf("GetAllLinks failed: %v", err)
	}

	if len(links1) != 2 {
		t.Errorf("GetAllLinks want: %v, got: %v", 1, len(links1))
	}
	if len(links2) != 1 {
		t.Errorf("GetAllLinks want: %v, got: %v", 1, len(links2))
	}
}

func TestLinkRepo_UpdateLastEvent(t *testing.T) {
	f := prepare(t, "SQL")
	defer f.close()

	err := f.repo.ChatRepo.CreateChat(f.ctx, 123)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}
	tags := []string{"1", "2", "3"}
	filters := []string{"f1", "f2"}
	url := "https://test.ru"
	_, err = f.repo.LinkRepo.AddLink(f.ctx, 123, url, tags, filters)
	if err != nil {
		t.Fatalf("AddLink failed: %v", err)
	}
	newTime := time.Date(2099, time.April, 1, 0, 0, 0, 0, time.UTC)
	err = f.repo.LinkRepo.UpdateLastEvent(f.ctx, url, newTime)
	if err != nil {
		t.Fatalf("UpdateLastEvent failed: %v", err)
	}
	links, err := f.repo.LinkRepo.GetLinksBatch(f.ctx, 5, 0)
	if err != nil {
		t.Fatalf("GetAllLinks failed: %v", err)
	}

	if links[0].LastEventAt.UTC() != newTime {
		t.Errorf("UpdateLastEvent want: %v, got: %v", newTime, links[0].LastChecked)
	}
}
