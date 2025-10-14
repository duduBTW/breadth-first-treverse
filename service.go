package main

import (
	"bytes"
	"encoding/json"
	"net/http"
)

const url = "https://graphql.anilist.co/"

type Studio struct {
	Id     int
	Name   string
	Animes []Anime
}

type Anime struct {
	Id         int
	Title      string
	CoverImage string
	Characters []Character
}

type Character struct {
	Id          int
	Role        string
	Name        string
	Image       string
	VoiceActors []VoiceActor
}

type VoiceActor struct {
	Id    int
	Name  string
	Image string
}

type AniListMediaResponse struct {
	Data struct {
		Media struct {
			ID    int `json:"id"`
			Title struct {
				UserPreferred string `json:"userPreferred"`
			} `json:"title"`
			Characters struct {
				Edges []struct {
					Role string `json:"role"`
					Node struct {
						ID   int `json:"id"`
						Name struct {
							UserPreferred string `json:"userPreferred"`
						} `json:"name"`
						Image struct {
							Large string `json:"large"`
						} `json:"image"`
					} `json:"node"`
					VoiceActors []struct {
						ID   int `json:"id"`
						Name struct {
							UserPreferred string `json:"userPreferred"`
						} `json:"name"`
						Image struct {
							Large string `json:"large"`
						} `json:"image"`
					} `json:"voiceActors"`
				} `json:"edges"`
			} `json:"characters"`
		} `json:"Media"`
	} `json:"data"`
}

type AniListStudioResponse struct {
	Data struct {
		Studio struct {
			ID    int    `json:"id"`
			Name  string `json:"name"`
			Media struct {
				PageInfo struct {
					Total       int  `json:"total"`
					CurrentPage int  `json:"currentPage"`
					HasNextPage bool `json:"hasNextPage"`
				} `json:"pageInfo"`
				Nodes []struct {
					ID    int `json:"id"`
					Title struct {
						UserPreferred string `json:"userPreferred"`
					} `json:"title"`
					CoverImage struct {
						Large string `json:"large"`
					} `json:"coverImage"`
				} `json:"nodes"`
			} `json:"media"`
		} `json:"Studio"`
	} `json:"data"`
}

func fetchStudio() Studio {
	var jsonStr = []byte(`{
			"query": "query ($studioId: Int, $page: Int) {\n  Studio(id: $studioId) {\n    id\n    name\n    media(page: $page, sort: POPULARITY_DESC) {\n      pageInfo {\n        total\n        currentPage\n        hasNextPage\n      }\n      nodes {\n        id\n        title {\n          userPreferred\n        }\n        coverImage {\n          large\n        }\n      }\n    }\n  }\n}\n",
			"variables": {
					"studioId": 6170,
					"page": 1
			}
	}`)

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonStr))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	var result AniListStudioResponse
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		panic(err)
	}

	var studio = Studio{
		Id:     result.Data.Studio.ID,
		Name:   result.Data.Studio.Name,
		Animes: make([]Anime, len(result.Data.Studio.Media.Nodes)),
	}

	for index, anime := range result.Data.Studio.Media.Nodes {
		studio.Animes[index] = Anime{
			Id:         anime.ID,
			Title:      anime.Title.UserPreferred,
			CoverImage: anime.CoverImage.Large,
		}
	}

	return studio
}

func fetchAnimeDetails(anime Anime) Anime {
	query := `
		query ($id: Int) {
			Media(id: $id) {
				id
				title {
					userPreferred
				}
				characters(perPage: 6, sort: [ROLE, RELEVANCE, ID]) {
					edges {
						role
						node {
							name {
								userPreferred
							}
							image {
								large
							}
						}
						voiceActors(language: JAPANESE, sort: [RELEVANCE, ID]) {
							id
							name {
								userPreferred
							}
							image {
								large
							}
						}
					}
				}
			}
		}`

	payload := map[string]interface{}{
		"query": query,
		"variables": map[string]interface{}{
			"id": anime.Id,
		},
	}

	jsonBytes, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBytes))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	var result AniListMediaResponse
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		panic(err)
	}

	for _, edge := range result.Data.Media.Characters.Edges {
		character := Character{
			Id:          edge.Node.ID,
			Role:        edge.Role,
			Name:        edge.Node.Name.UserPreferred,
			Image:       edge.Node.Image.Large,
			VoiceActors: make([]VoiceActor, len(edge.VoiceActors)),
		}

		for index, voiceActor := range edge.VoiceActors {
			character.VoiceActors[index] = VoiceActor{
				Id:    voiceActor.ID,
				Name:  voiceActor.Name.UserPreferred,
				Image: voiceActor.Image.Large,
			}
		}

		anime.Characters = append(anime.Characters, character)
	}

	return anime
}

func Fetch() Studio {
	studio := fetchStudio()
	searchedAnimes := map[int]bool{}
	for i := 0; i < 8; i++ {
		if i > len(studio.Animes)-1 {
			break
		}

		if searchedAnimes[studio.Animes[i].Id] {
			continue
		}

		searchedAnimes[studio.Animes[i].Id] = true
		studio.Animes[i] = fetchAnimeDetails(studio.Animes[i])
	}

	return studio
}
