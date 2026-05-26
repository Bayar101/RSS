package cli

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/bayar101/rss/internal/config"
	"github.com/bayar101/rss/internal/database"
	"github.com/bayar101/rss/internal/rss"
	"github.com/google/uuid"
)

type State struct {
	Cfg *config.Config
	Db *database.Queries
}

type Command struct {
	Name string
	Args []string
}

type Commands struct {
	List map[string]func(*State, Command) error
}

func MiddlewareLoggedIn(handler func(*State, Command) error) func(*State, Command) error{
	return func(s *State, cmd Command) error {
		if s.Cfg.CurrentUser.ID == 0 {
			fmt.Println("User not logged in")
			os.Exit(1)
			return nil
		}
		return handler(s, cmd)
	}
}

func (c *Commands) Run(s *State, cmd Command) error {
	handler, ok := c.List[cmd.Name]
	if !ok {
		return fmt.Errorf("Unknown command: %s", cmd.Name)
	}
	return handler(s, cmd)
}

func (c *Commands) Register(name string, f func(*State, Command) error) {
	c.List[name] = f
}

func HandlerLogin(s *State, cmd Command) error {
	var err error
	if len(cmd.Args) != 1 {
		return fmt.Errorf("login command requires exactly one argument")
	}

	username := cmd.Args[0]
	if username == "" {
		return fmt.Errorf("Username cannot be empty")
	}

	user, err := s.Db.GetUser(context.Background(), username)
	if err != nil {
		fmt.Println("Error getting user:", err)
		os.Exit(1)
		return nil
	}

	if user.ID == 0 {
		fmt.Println("User not found")
		os.Exit(1)
		return nil
	}

	s.Cfg, err = s.Cfg.SetUser(user)
	if err != nil {
		fmt.Println("Error setting user:", err)
		os.Exit(1)
		return nil
	}

	// fmt.Println(username)
	fmt.Printf("Welcome - '%s'\n", username)
	return nil
}

func HandlerRegister(s *State, cmd Command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("register command requires exactly one argument")
	}

	username := cmd.Args[0]
	if username == "" {
		return fmt.Errorf("Username cannot be empty")
	}

	user, err := s.Db.CreateUser(context.Background(), database.CreateUserParams{
		ID: int32(uuid.New().ID()),
		CreatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		UpdatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		Name: username,
	})
	if err != nil {
		fmt.Println("Error creating user:", err)
		os.Exit(1)
	}

	_, err = s.Cfg.SetUser(user)
	if err != nil {
		fmt.Println("Error setting user:", err)
		os.Exit(1)
	}

	fmt.Printf("User '%s' registered successfully\n", username)
	fmt.Println(user)

	return nil
}

func HandleReset(s *State, cmd Command) error {
	err := s.Db.DeleteAllUsers(context.Background())
	if err != nil {
		fmt.Println("Error deleting users:", err)
		os.Exit(1)
		return nil
	}

	fmt.Println("All users deleted successfully")
	return nil
}

func HandleUserList(s *State, cmd Command) error {
	users, err := s.Db.GetUsers(context.Background())
	if err != nil {
		fmt.Println("Error getting users:", err)
		os.Exit(1)
		return nil
	}

	currentUser := s.Cfg.CurrentUserName

	fmt.Println("Users:")
	for _, user := range users {
		if user.Name == currentUser {
			fmt.Printf("* %s (current)\n", user.Name)
		}else {
			fmt.Printf("* %s\n", user.Name)
		}
	}

	return nil
}

func HandleAgg(s *State, cmd Command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("agg command requires exactly one argument")
	}

	timeBetweenRequests := cmd.Args[0]
	if timeBetweenRequests == "" {
		return fmt.Errorf("time between requests cannot be empty")
	}

	timeDuration, err := time.ParseDuration(timeBetweenRequests)
	if err != nil {
		return fmt.Errorf("invalid time between requests: %w", err)
	}

	fmt.Printf("Collecting feeds every %s\n", timeDuration)

	ticker := time.NewTicker(timeDuration)

	for ; ; <-ticker.C {
		ScrapeFeeds(s)
	}





	// feed, err := rss.FetchFeed(context.Background(), url)
	// if err != nil {
	// 	fmt.Println("Error fetching feed:", err)
	// 	os.Exit(1)
	// 	return nil
	// }

	// fmt.Println(feed)
	// return nil
}

func HandleAddFeed(s *State, cmd Command) error {
	if len(cmd.Args) != 2 {
		return fmt.Errorf("add-feed command requires exactly two arguments (name and url)")
	}
	name := cmd.Args[0]
	url := cmd.Args[1]
	if name == "" || url == "" {
		return fmt.Errorf("name and url cannot be empty")
	}

	if s.Cfg.CurrentUser.ID == 0 {
		return fmt.Errorf("user not logged in")
	}

	feed, err := s.Db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID: int32(uuid.New().ID()),
		CreatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		UpdatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		Name: name,
		Url: url,
		UserID: s.Cfg.CurrentUser.ID,
	})
	if err != nil {
		fmt.Println("Error creating feed:", err)
		return err
	}

	err = HandleFollow(s, Command{Name: "follow", Args: []string{url}})
	if err != nil {
		return err
	}

	fmt.Printf("Feed '%s' added successfully\n", name)
	fmt.Println(feed)
	return nil
}

func HandleFeedList(s *State, cmd Command) error {
	feeds, err := s.Db.GetFeeds(context.Background())
	if err != nil {
		fmt.Println("Error getting feeds:", err)
		return err
	}
	fmt.Println("Feeds:")
	for _, feed := range feeds {
		fmt.Println(feed)
	}
	return nil
}

func HandleFollow(s *State, cmd Command) error {
	if s.Cfg.CurrentUser.ID == 0 {
		return fmt.Errorf("user not logged in")
	}

	if len(cmd.Args) != 1 {
		return fmt.Errorf("follow command requires exactly one argument (feed url)")
	}

	feedUrl := cmd.Args[0]
	if feedUrl == "" {
		return fmt.Errorf("feed url cannot be empty")
	}

	feed, err := s.Db.GetFeed(context.Background(), feedUrl)
	if err != nil {
		return fmt.Errorf("error getting feed: %w", err)
	}

	if feed.ID == 0 {
		return fmt.Errorf("feed not found")
	}

	feedFollow, err := s.Db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID: int32(uuid.New().ID()),
		CreatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		UpdatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		UserID: s.Cfg.CurrentUser.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("error creating feed follow: %w", err)
	}

	fmt.Printf("Feed '%s' followed by '%s'\n", feedFollow.FeedName, feedFollow.UserName)
	return nil
}

func HandleFollowing(s *State, cmd Command) error {
	if s.Cfg.CurrentUser.ID == 0 {
		return fmt.Errorf("user not logged in")
	}

	following, err := s.Db.GetFeedFollowsForUser(context.Background(), s.Cfg.CurrentUser.ID)
	if err != nil {
		return fmt.Errorf("error getting following: %w", err)
	}
	fmt.Println("Following:")
	for _, follow := range following {
		fmt.Println(follow.FeedName)
	}
	return nil
}

func HandleUnfollow(s *State, cmd Command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("unfollow command requires exactly one argument (feed url)")
	}

	feedUrl := cmd.Args[0]
	if feedUrl == "" {
		return fmt.Errorf("feed url cannot be empty")
	}

	feed, err := s.Db.GetFeed(context.Background(), feedUrl)
	if err != nil {
		return fmt.Errorf("error getting feed: %w", err)
	}
	if feed.ID == 0 {
		return fmt.Errorf("feed not found")
	}

	err = s.Db.UnFollowFeed(context.Background(), database.UnFollowFeedParams{
		UserID: s.Cfg.CurrentUser.ID,
		FeedID: feed.ID,
	})

	if err != nil {
		return fmt.Errorf("error unfollowing feed: %w", err)
	}

	fmt.Printf("Feed '%s' unfollowed by '%s'\n", cmd.Args[0], s.Cfg.CurrentUser.Name)
	
	return nil
}

func ScrapeFeeds (s *State) error{
	list, err := s.Db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("error getting next feed to fetch: %w", err)
	}

	for _, feed := range list {
		err := s.Db.MarkFeedFetched(context.Background(), feed.ID)
		if err != nil {
			return fmt.Errorf("error marking feed as fetched: %w", err)
		}
		feedItem, err := rss.FetchFeed(context.Background(), feed.Url)
		if err != nil {
			return fmt.Errorf("error fetching feed: %w", err)
		}
		for _, item := range feedItem.Channel.Item {
			fmt.Println(item.Title)
			post, err := s.Db.GetPostByUrl(context.Background(), item.Link)
			if err != nil && err != sql.ErrNoRows {
				return fmt.Errorf("error getting post by url: %w", err)
			}
			if post.ID != 0 {
				fmt.Println("Post already exists")
				continue
			}

			publishedAt, err := time.Parse(time.RFC1123, item.PubDate)
			if err != nil {
				return fmt.Errorf("error parsing published at: %w", err)
			}

			newPost, err := s.Db.CreatePost(context.Background(), database.CreatePostParams{
				ID: int32(uuid.New().ID()),
				CreatedAt: sql.NullTime{Time: time.Now(), Valid: true},
				UpdatedAt: sql.NullTime{Time: time.Now(), Valid: true},
				Title: sql.NullString{String: item.Title, Valid: true},
				Url: item.Link,
				Description: sql.NullString{String: item.Description, Valid: true},
				PublishedAt: sql.NullTime{Time: publishedAt, Valid: true},
				FeedID: feed.ID,
			})
			if err != nil {
				return fmt.Errorf("error creating post: %w", err)
			}

			fmt.Printf("Created post '%s' for feed '%s'\n", newPost.Title.String, feed.Name)
		}
	}
	
	return nil
}

func HandleBrowse(s *State, cmd Command) error {

	limit := 2

	if len(cmd.Args) > 0 {
		limitInt, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			return fmt.Errorf("error parsing limit: %w", err)
		}
		limit = limitInt
	}
	
	posts, err := s.Db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: s.Cfg.CurrentUser.ID,
		Limit: int32(limit),
	})
	if err != nil {
		return fmt.Errorf("error getting posts for user: %w", err)
	}
	fmt.Printf("Posts (%d) for user '%s':\n", len(posts), s.Cfg.CurrentUser.Name)
	for _, post := range posts {
		fmt.Println(post.Title.String)
	}
	return nil
}