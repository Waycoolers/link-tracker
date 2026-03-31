package sql_test

import "testing"

func TestTagRepo_AddTag(t *testing.T) {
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
	id, err := f.repo.LinkRepo.GetSubscriptionID(f.ctx, 123, link.URL)
	if err != nil {
		t.Fatalf("GetSubscriptionID failed: %v", err)
	}
	err = f.repo.TagRepo.AddTag(f.ctx, id, "4")
	if err != nil {
		t.Fatalf("AddTag failed: %v", err)
	}
	links, err := f.repo.LinkRepo.GetLinks(f.ctx, 123)
	if err != nil {
		t.Fatalf("GetLinks failed: %v", err)
	}

	expected := []string{"1", "2", "3", "4"}
	if !equalSlices(links[0].Tags, expected) {
		t.Fatalf("AddTag failed: expected %v, got %v", expected, links[0].Tags)
	}
}

func TestTagRepo_RemoveTag(t *testing.T) {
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
	id, err := f.repo.LinkRepo.GetSubscriptionID(f.ctx, 123, link.URL)
	if err != nil {
		t.Fatalf("GetSubscriptionID failed: %v", err)
	}
	err = f.repo.TagRepo.RemoveTag(f.ctx, id, "3")
	if err != nil {
		t.Fatalf("RemoveTag failed: %v", err)
	}
	links, err := f.repo.LinkRepo.GetLinks(f.ctx, 123)
	if err != nil {
		t.Fatalf("GetLinks failed: %v", err)
	}

	expected := []string{"1", "2"}
	if !equalSlices(links[0].Tags, expected) {
		t.Fatalf("RemoveTag failed: expected %v, got %v", expected, links[0].Tags)
	}
}

func TestTagRepo_GetTags(t *testing.T) {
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
	id, err := f.repo.LinkRepo.GetSubscriptionID(f.ctx, 123, link.URL)
	if err != nil {
		t.Fatalf("GetSubscriptionID failed: %v", err)
	}
	getTags, err := f.repo.TagRepo.GetTags(f.ctx, id)
	if err != nil {
		t.Fatalf("GetTags failed: %v", err)
	}

	expected := []string{"1", "2", "3"}
	if !equalSlices(getTags, expected) {
		t.Fatalf("GetTags failed: expected %v, got %v", expected, getTags)
	}
}

func TestTagRepo_ReplaceTags(t *testing.T) {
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
	id, err := f.repo.LinkRepo.GetSubscriptionID(f.ctx, 123, link.URL)
	if err != nil {
		t.Fatalf("GetSubscriptionID failed: %v", err)
	}
	newTags := []string{"t1", "t2"}
	err = f.repo.TagRepo.ReplaceTags(f.ctx, id, newTags)
	if err != nil {
		t.Fatalf("ReplaceTags failed: %v", err)
	}
	links, err := f.repo.LinkRepo.GetLinks(f.ctx, 123)
	if err != nil {
		t.Fatalf("GetLinks failed: %v", err)
	}

	expected := newTags
	if !equalSlices(links[0].Tags, expected) {
		t.Fatalf("ReplaceTags failed: expected %v, got %v", expected, links[0].Tags)
	}
}
