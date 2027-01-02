package api

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gomodule/redigo/redis"
)

var allowedURLs = []string{
	"https://tools.typinks.com",
	"https://tools.typinks.com/blog",
	"https://tools.typinks.com/blog/comment-tester-sse-en-ligne",
	"https://tools.typinks.com/blog/how-to-test-sse-online",
	"https://tools.typinks.com/kroenger-poster-generator",
	"https://tools.typinks.com/redis-lua",
	"https://tools.typinks.com/slide-puzzle",
	"https://tools.typinks.com/sse",
	"https://tools.typinks.com/sudoku",
	"https://tools.typinks.com/chat",
	"https://tools.typinks.com/image-chat",
	"https://tools.typinks.com/text-editor",
	"https://tools.typinks.com/planner",
	"https://tools.typinks.com/prelims-marks-calculator",
	"https://tools.typinks.com/life-time-calculator",
	"https://tools.typinks.com/typinks-poster-generator",
	"https://tools.typinks.com/blog/comment-jouer-au-jeu-puzzle-coulissant-en-ligne",
	"https://tools.typinks.com/blog/comment-jouer-au-sudoku-en-ligne-gratuit-illimite",
	"https://tools.typinks.com/blog/comment-tester-sse-en-ligne",
	"https://tools.typinks.com/blog/comment-utiliser-le-calculateur-notes-examens-preliminaires-en-ligne",
	"https://tools.typinks.com/blog/comment-utiliser-le-calculateur-temps-vie-en-ligne",
	"https://tools.typinks.com/blog/comment-utiliser-le-generateur-affiches-kroenger-en-ligne",
	"https://tools.typinks.com/blog/comment-utiliser-le-generateur-affiches-typinks-en-ligne",
	"https://tools.typinks.com/blog/comment-utiliser-le-testeur-en-ligne-de-script-lua-redis",
	"https://tools.typinks.com/blog/how-to-play-slide-puzzle-game-online",
	"https://tools.typinks.com/blog/how-to-play-sudoku-online-free-unlimited",
	"https://tools.typinks.com/blog/how-to-test-redis-lua-script-online",
	"https://tools.typinks.com/blog/how-to-test-sse-online",
	"https://tools.typinks.com/blog/how-to-use-kroenger-poster-generator-online",
	"https://tools.typinks.com/blog/how-to-use-life-time-calculator-online",
	"https://tools.typinks.com/blog/how-to-use-prelims-marks-calculator-online",
	"https://tools.typinks.com/blog/how-to-use-typinks-poster-generator-online",
	"https://tools.typinks.com/blog/how-to-use-free-online-text-editor",
	"https://tools.typinks.com/blog/comment-utiliser-editeur-texte-en-ligne-gratuit",
	"https://tools.typinks.com/blog/how-tunc-works-live-map",
	"https://tools.typinks.com/json-formatter",
	"https://tools.typinks.com/blog/how-to-format-and-validate-json-online",
	"https://tools.typinks.com/blog/comment-formater-et-valider-json-en-ligne",
	"https://tools.typinks.com/base64-url-encoder",
	"https://tools.typinks.com/blog/how-to-encode-decode-base64-url-online",
	"https://tools.typinks.com/blog/comment-encoder-decoder-base64-url-en-ligne",
	"https://tools.typinks.com/jwt-decoder",
	"https://tools.typinks.com/blog/how-to-decode-jwt-online",
	"https://tools.typinks.com/blog/comment-decoder-jwt-en-ligne",
	"https://tools.typinks.com/regex-tester",
	"https://tools.typinks.com/blog/how-to-test-regex-online",
	"https://tools.typinks.com/blog/comment-tester-regex-en-ligne",
	"https://tools.typinks.com/cron-explainer",
	"https://tools.typinks.com/blog/how-to-read-cron-expressions-online",
	"https://tools.typinks.com/blog/comment-lire-expressions-cron-en-ligne",
	"https://tools.typinks.com/uuid-hash-generator",
	"https://tools.typinks.com/blog/how-to-generate-uuid-and-hash-online",
	"https://tools.typinks.com/blog/comment-generer-uuid-et-hash-en-ligne",
	"https://tools.typinks.com/timestamp-converter",
	"https://tools.typinks.com/blog/how-to-convert-unix-timestamp-online",
	"https://tools.typinks.com/blog/comment-convertir-timestamp-unix-en-ligne",
	"https://tools.typinks.com/suggestions",
	"https://tools.typinks.com/mp3-tag-editor",
	"https://tools.typinks.com/blog/how-to-edit-mp3-tags-online",
	"https://tools.typinks.com/blog/comment-modifier-tags-mp3-en-ligne",
	"https://tools.typinks.com/png-compressor",
	"https://tools.typinks.com/blog/how-to-compress-png-online",
	"https://tools.typinks.com/blog/comment-compresser-png-en-ligne",
	"https://tools.typinks.com/gif-maker",
	"https://tools.typinks.com/blog/how-to-make-a-gif-online",
	"https://tools.typinks.com/blog/comment-creer-un-gif-en-ligne",
}

var allowedUsers = []string{
	"adharsh", "benny", "ouseph", "stephen", "martin", "santhosh", "reju",
	"job", "baby", "abin", "tinil", "dolly", "jojo", "dominic", "jobin",
	"scott", "mati", "lucas", "reynolds", "edison", "shibu", "ruban",
	"peter", "sebastian", "lalan", "sansilo", "tomy", "joy",
}

type ChatMessage struct {
	User             string `json:"user"`
	Message          string `json:"message"`
	Timezone         string `json:"timezone"`
	LocalTime        string `json:"local_time"`
	Language         string `json:"language"`
	ScreenResolution string `json:"screen_resolution"`
	UserAgent        string `json:"user_agent"`
	Platform         string `json:"platform"`
	IP               string `json:"ip"`
	Timestamp        int64  `json:"timestamp"`
}

type ChatUIData struct {
	User      string `json:"user"`
	Message   string `json:"message"`
	Timestamp int64  `json:"timestamp"`
}

type ImageChatMessage struct {
	User      string `json:"user"`
	ImageURL  string `json:"image_url"`
	Timestamp int64  `json:"timestamp"`
	Deleted   bool   `json:"deleted,omitempty"`
	DeletedAt int64  `json:"deleted_at,omitempty"`
}

// Suggestion stores one public feature request. IP is kept for moderation and never sent to the UI.
type Suggestion struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Timestamp   int64  `json:"timestamp"`
	IP          string `json:"ip,omitempty"`
	DeletedAt   int64  `json:"deleted_at,omitempty"`
}

const (
	// Hash of suggestion ID -> JSON, so a delete is a single atomic field move
	suggestionsKey = "typinks-suggestions"
	// Deleted suggestions are moved here and kept until the admin clears them by hand
	deletedSuggestionsKey = "typinks-suggestions-deleted"
	// Redis allows values up to 512 MB, far beyond anything useful, so cap descriptions at a readable size
	maxSuggestionNameLength        = 120
	maxSuggestionDescriptionLength = 5000
	maxSuggestions                 = 1000
	suggestionCooldownSeconds      = 30
)

const imageChatFolder = "image-chat/"

// Deleted images are moved here and kept until the admin removes them from the bucket by hand
const deletedImageChatFolder = "image-chat-deleted/"

const maxImageSize = 15 * 1024 * 1024

var imageExtensions = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

func isUserAllowed(user string) bool {
	for _, allowedUser := range allowedUsers {
		if user == allowedUser {
			return true
		}
	}
	return false
}

func addChatMessage(conn redis.Conn, msgJSON string) error {
	redisKey := "typinks-chat-room"

	// Send both commands sequentially via pipeline/multi to avoid unnecessary round-trips
	if err := conn.Send("LPUSH", redisKey, msgJSON); err != nil {
		return err
	}
	if err := conn.Send("LTRIM", redisKey, 0, 999); err != nil {
		return err
	}

	// Flush and receive replies
	if err := conn.Flush(); err != nil {
		return err
	}
	_, err := conn.Do("")
	return err
}

func addImageChatMessage(conn redis.Conn, message ImageChatMessage) error {
	messageJSON, err := json.Marshal(message)
	if err != nil {
		return err
	}

	if err := conn.Send("LPUSH", "typinks-image-chat-room", messageJSON); err != nil {
		return err
	}
	if err := conn.Send("LTRIM", "typinks-image-chat-room", 0, 999); err != nil {
		return err
	}
	if err := conn.Flush(); err != nil {
		return err
	}
	_, err = conn.Do("")
	return err
}

// Redis logic for retrieving the last 100 messages
func getChatMessages(conn redis.Conn) ([]string, error) {
	redisKey := "typinks-chat-room"
	// LRANGE key 0 -1 returns all existing items (which is max 100 due to LTRIM)
	messages, err := redis.Strings(conn.Do("LRANGE", redisKey, 0, -1))
	if err != nil {
		return nil, err
	}
	return messages, nil
}

func getImageChatMessages(conn redis.Conn) ([]ImageChatMessage, error) {
	rawMessages, err := redis.Strings(conn.Do("LRANGE", "typinks-image-chat-room", 0, -1))
	if err != nil {
		return nil, err
	}

	messages := make([]ImageChatMessage, 0, len(rawMessages))
	for _, rawMessage := range rawMessages {
		var message ImageChatMessage
		if err := json.Unmarshal([]byte(rawMessage), &message); err != nil {
			log.Printf("Error unmarshaling image chat message: %v", err)
			continue
		}
		if message.Deleted {
			continue
		}
		messages = append(messages, message)
	}
	return messages, nil
}

func newSupabaseS3Client() (*s3.Client, string, string, error) {
	bucket := os.Getenv("SUPABASE_IMAGE_CHAT_BUCKET")
	s3Endpoint := strings.TrimRight(os.Getenv("SUPABASE_S3_ENDPOINT"), "/")
	s3AccessKeyID := os.Getenv("SUPABASE_S3_ACCESS_KEY_ID")
	s3SecretAccessKey := os.Getenv("SUPABASE_S3_SECRET_ACCESS_KEY")
	if bucket == "" || s3Endpoint == "" || s3AccessKeyID == "" || s3SecretAccessKey == "" {
		return nil, "", "", fmt.Errorf("Supabase image chat configuration is missing")
	}

	awsConfig, err := config.LoadDefaultConfig(
		context.Background(),
		config.WithRegion("ap-southeast-2"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(s3AccessKeyID, s3SecretAccessKey, "")),
	)
	if err != nil {
		return nil, "", "", fmt.Errorf("create S3 configuration: %w", err)
	}
	s3Client := s3.NewFromConfig(awsConfig, func(options *s3.Options) {
		options.BaseEndpoint = aws.String(s3Endpoint)
		options.UsePathStyle = true
	})
	return s3Client, bucket, s3Endpoint, nil
}

// publicImagePrefix is the public URL prefix that uploaded image object names are appended to
func publicImagePrefix(s3Endpoint string, bucket string) (string, error) {
	publicBaseURL, err := publicSupabaseURL(s3Endpoint)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/storage/v1/object/public/%s/", publicBaseURL, url.PathEscape(bucket)), nil
}

func uploadImageToSupabase(image io.Reader, contentType string) (string, error) {
	s3Client, bucket, s3Endpoint, err := newSupabaseS3Client()
	if err != nil {
		return "", err
	}

	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("generate image key: %w", err)
	}
	objectName := fmt.Sprintf("%s%d-%x%s", imageChatFolder, time.Now().UnixNano(), randomBytes, imageExtensions[contentType])
	_, err = s3Client.PutObject(context.Background(), &s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(objectName),
		Body:        image,
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return "", fmt.Errorf("upload image through S3: %w", err)
	}

	prefix, err := publicImagePrefix(s3Endpoint, bucket)
	if err != nil {
		return "", err
	}
	return prefix + objectName, nil
}

// copyImageToDeletedFolder copies an image chat file into the deleted folder and returns
// the original object name along with the public URL of the copy
func copyImageToDeletedFolder(s3Client *s3.Client, bucket string, s3Endpoint string, imageURL string) (string, string, error) {
	prefix, err := publicImagePrefix(s3Endpoint, bucket)
	if err != nil {
		return "", "", err
	}
	objectName := strings.TrimPrefix(imageURL, prefix)
	if objectName == imageURL || !strings.HasPrefix(objectName, imageChatFolder) {
		return "", "", fmt.Errorf("image URL is not in the image chat folder: %s", imageURL)
	}
	deletedObjectName := deletedImageChatFolder + strings.TrimPrefix(objectName, imageChatFolder)

	_, err = s3Client.CopyObject(context.Background(), &s3.CopyObjectInput{
		Bucket:     aws.String(bucket),
		CopySource: aws.String(bucket + "/" + objectName),
		Key:        aws.String(deletedObjectName),
	})
	if err != nil {
		return "", "", fmt.Errorf("copy image through S3: %w", err)
	}
	return objectName, prefix + deletedObjectName, nil
}

func findImageChatMessage(rawMessages []string, imageURL string) int {
	for index, rawMessage := range rawMessages {
		var message ImageChatMessage
		if err := json.Unmarshal([]byte(rawMessage), &message); err == nil && !message.Deleted && message.ImageURL == imageURL {
			return index
		}
	}
	return -1
}

func imageChatMessageExists(conn redis.Conn, imageURL string) (bool, error) {
	rawMessages, err := redis.Strings(conn.Do("LRANGE", "typinks-image-chat-room", 0, -1))
	if err != nil {
		return false, err
	}
	return findImageChatMessage(rawMessages, imageURL) != -1, nil
}

// markImageChatMessageDeleted flags the entry for imageURL as deleted and points it at the moved file.
// WATCH guards the list index against an upload shifting it between LRANGE and LSET.
func markImageChatMessageDeleted(conn redis.Conn, imageURL string, movedImageURL string) (bool, error) {
	for attempt := 0; attempt < 5; attempt++ {
		if _, err := conn.Do("WATCH", "typinks-image-chat-room"); err != nil {
			return false, err
		}
		rawMessages, err := redis.Strings(conn.Do("LRANGE", "typinks-image-chat-room", 0, -1))
		if err != nil {
			conn.Do("UNWATCH")
			return false, err
		}
		index := findImageChatMessage(rawMessages, imageURL)
		if index == -1 {
			conn.Do("UNWATCH")
			return false, nil
		}

		var message ImageChatMessage
		json.Unmarshal([]byte(rawMessages[index]), &message)
		message.ImageURL = movedImageURL
		message.Deleted = true
		message.DeletedAt = time.Now().Unix()
		messageJSON, err := json.Marshal(message)
		if err != nil {
			conn.Do("UNWATCH")
			return false, err
		}

		conn.Send("MULTI")
		conn.Send("LSET", "typinks-image-chat-room", index, messageJSON)
		reply, err := conn.Do("EXEC")
		if err != nil {
			return false, err
		}
		// A nil reply means the list changed under us, so read it again
		if reply != nil {
			return true, nil
		}
	}
	return false, fmt.Errorf("image chat list kept changing while marking an image deleted")
}

func isAdminPasscodeValid(passcode string) bool {
	adminPasscode := os.Getenv("IMAGE_CHAT_ADMIN_PASSCODE")
	if adminPasscode == "" || passcode == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(passcode), []byte(adminPasscode)) == 1
}

func handleImageChatDelete(w http.ResponseWriter, r *http.Request, conn redis.Conn) {
	var request struct {
		ImageURL string `json:"image_url"`
		Passcode string `json:"passcode"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&request); err != nil || request.ImageURL == "" {
		sendResponse(w, "Invalid delete request", http.StatusBadRequest)
		return
	}

	if !isAdminPasscodeValid(request.Passcode) {
		sendResponse(w, "Wrong passcode", http.StatusUnauthorized)
		return
	}

	exists, err := imageChatMessageExists(conn, request.ImageURL)
	if err != nil {
		log.Printf("Error reading image chat messages: %v", err)
		sendResponse(w, "Unable to delete image message", http.StatusInternalServerError)
		return
	}
	if !exists {
		sendResponse(w, "Image not found", http.StatusNotFound)
		return
	}

	s3Client, bucket, s3Endpoint, err := newSupabaseS3Client()
	if err != nil {
		log.Printf("Error creating S3 client: %v", err)
		sendResponse(w, "Unable to move image", http.StatusBadGateway)
		return
	}
	objectName, movedImageURL, err := copyImageToDeletedFolder(s3Client, bucket, s3Endpoint, request.ImageURL)
	if err != nil {
		log.Printf("Error moving image chat file: %v", err)
		sendResponse(w, "Unable to move image", http.StatusBadGateway)
		return
	}

	marked, err := markImageChatMessageDeleted(conn, request.ImageURL, movedImageURL)
	if err != nil {
		log.Printf("Error marking image chat message deleted: %v", err)
		sendResponse(w, "Unable to delete image message", http.StatusInternalServerError)
		return
	}
	if !marked {
		sendResponse(w, "Image not found", http.StatusNotFound)
		return
	}

	// The copy is safe in the deleted folder, so a failure here only leaves the original behind
	_, err = s3Client.DeleteObject(context.Background(), &s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(objectName),
	})
	if err != nil {
		log.Printf("Error removing original image chat file %s: %v", objectName, err)
	}
	sendResponse(w, "success", http.StatusOK)
}

func getSuggestions(conn redis.Conn) ([]Suggestion, error) {
	rawSuggestions, err := redis.Strings(conn.Do("HVALS", suggestionsKey))
	if err != nil {
		return nil, err
	}

	suggestions := make([]Suggestion, 0, len(rawSuggestions))
	for _, rawSuggestion := range rawSuggestions {
		var suggestion Suggestion
		if err := json.Unmarshal([]byte(rawSuggestion), &suggestion); err != nil {
			log.Printf("Error unmarshaling suggestion: %v", err)
			continue
		}
		suggestion.IP = ""
		suggestions = append(suggestions, suggestion)
	}
	// Newest first; hash values come back in no particular order
	sort.Slice(suggestions, func(i, j int) bool {
		return suggestions[i].Timestamp > suggestions[j].Timestamp
	})
	return suggestions, nil
}

func handleSuggestionCreate(w http.ResponseWriter, r *http.Request, conn redis.Conn, ip string) {
	var request struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	// 4 bytes per character covers any UTF-8 text at the maximum lengths, plus room for the JSON wrapping
	maxBody := int64((maxSuggestionNameLength+maxSuggestionDescriptionLength)*4 + 1024)
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&request); err != nil {
		sendResponse(w, "Invalid suggestion", http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(request.Name)
	description := strings.TrimSpace(request.Description)
	if name == "" || description == "" {
		sendResponse(w, "Name and description are required", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(name) > maxSuggestionNameLength {
		sendResponse(w, fmt.Sprintf("Name must be %d characters or fewer", maxSuggestionNameLength), http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(description) > maxSuggestionDescriptionLength {
		sendResponse(w, fmt.Sprintf("Description must be %d characters or fewer", maxSuggestionDescriptionLength), http.StatusBadRequest)
		return
	}

	count, err := redis.Int(conn.Do("HLEN", suggestionsKey))
	if err != nil {
		log.Printf("Error counting suggestions: %v", err)
		sendResponse(w, "Unable to save suggestion", http.StatusInternalServerError)
		return
	}
	if count >= maxSuggestions {
		sendResponse(w, "The suggestion box is full. Please try again later.", http.StatusServiceUnavailable)
		return
	}

	// One suggestion per IP every few seconds keeps casual spam out without needing accounts
	allowed, err := conn.Do("SET", "suggestion-rate:"+ip, 1, "EX", suggestionCooldownSeconds, "NX")
	if err != nil {
		log.Printf("Error checking suggestion rate limit: %v", err)
		sendResponse(w, "Unable to save suggestion", http.StatusInternalServerError)
		return
	}
	if allowed == nil {
		sendResponse(w, fmt.Sprintf("Please wait %d seconds between suggestions", suggestionCooldownSeconds), http.StatusTooManyRequests)
		return
	}

	randomBytes := make([]byte, 8)
	if _, err := rand.Read(randomBytes); err != nil {
		sendResponse(w, "Unable to save suggestion", http.StatusInternalServerError)
		return
	}
	suggestion := Suggestion{
		ID:          fmt.Sprintf("%d-%x", time.Now().UnixNano(), randomBytes),
		Name:        name,
		Description: description,
		Timestamp:   time.Now().Unix(),
		IP:          ip,
	}
	suggestionJSON, err := json.Marshal(suggestion)
	if err != nil {
		sendResponse(w, "Unable to save suggestion", http.StatusInternalServerError)
		return
	}
	if _, err := conn.Do("HSET", suggestionsKey, suggestion.ID, suggestionJSON); err != nil {
		log.Printf("Error saving suggestion: %v", err)
		sendResponse(w, "Unable to save suggestion", http.StatusInternalServerError)
		return
	}
	sendResponse(w, "success", http.StatusOK)
}

func handleSuggestionDelete(w http.ResponseWriter, r *http.Request, conn redis.Conn) {
	var request struct {
		ID       string `json:"id"`
		Passcode string `json:"passcode"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&request); err != nil || request.ID == "" {
		sendResponse(w, "Invalid delete request", http.StatusBadRequest)
		return
	}

	if !isAdminPasscodeValid(request.Passcode) {
		sendResponse(w, "Wrong passcode", http.StatusUnauthorized)
		return
	}

	rawSuggestion, err := redis.String(conn.Do("HGET", suggestionsKey, request.ID))
	if err == redis.ErrNil {
		sendResponse(w, "Suggestion not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("Error reading suggestion: %v", err)
		sendResponse(w, "Unable to delete suggestion", http.StatusInternalServerError)
		return
	}

	var suggestion Suggestion
	if err := json.Unmarshal([]byte(rawSuggestion), &suggestion); err != nil {
		log.Printf("Error unmarshaling suggestion %s: %v", request.ID, err)
	}
	suggestion.DeletedAt = time.Now().Unix()
	archivedJSON, err := json.Marshal(suggestion)
	if err != nil {
		archivedJSON = []byte(rawSuggestion)
	}

	// Archive and remove in one transaction so a suggestion is never lost or left in both places
	conn.Send("MULTI")
	conn.Send("HSET", deletedSuggestionsKey, request.ID, archivedJSON)
	conn.Send("HDEL", suggestionsKey, request.ID)
	if _, err := conn.Do("EXEC"); err != nil {
		log.Printf("Error deleting suggestion %s: %v", request.ID, err)
		sendResponse(w, "Unable to delete suggestion", http.StatusInternalServerError)
		return
	}
	sendResponse(w, "success", http.StatusOK)
}

func publicSupabaseURL(s3Endpoint string) (string, error) {
	endpointURL, err := url.Parse(s3Endpoint)
	if err != nil || endpointURL.Scheme != "https" || !strings.HasSuffix(endpointURL.Host, ".storage.supabase.co") {
		return "", fmt.Errorf("invalid Supabase S3 endpoint")
	}

	projectRef := strings.TrimSuffix(endpointURL.Host, ".storage.supabase.co")
	return "https://" + projectRef + ".supabase.co", nil
}

func handleImageChatUpload(w http.ResponseWriter, r *http.Request, conn redis.Conn) {
	r.Body = http.MaxBytesReader(w, r.Body, maxImageSize+1024*1024)
	if err := r.ParseMultipartForm(maxImageSize + 1024*1024); err != nil {
		sendResponse(w, "Image must be 15 MB or smaller", http.StatusRequestEntityTooLarge)
		return
	}

	user := r.FormValue("user")
	if !isUserAllowed(user) {
		sendResponse(w, "quién eres?", http.StatusForbidden)
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		sendResponse(w, "An image is required", http.StatusBadRequest)
		return
	}
	defer file.Close()
	if header.Size > maxImageSize {
		sendResponse(w, "Image must be 15 MB or smaller", http.StatusRequestEntityTooLarge)
		return
	}

	imageHeader := make([]byte, 512)
	bytesRead, err := io.ReadFull(file, imageHeader)
	if err != nil && err != io.ErrUnexpectedEOF {
		sendResponse(w, "Unable to read image", http.StatusBadRequest)
		return
	}
	imageHeader = imageHeader[:bytesRead]
	contentType := http.DetectContentType(imageHeader)
	if _, allowed := imageExtensions[contentType]; !allowed {
		sendResponse(w, "Only JPEG, PNG, GIF, and WebP images are allowed", http.StatusUnsupportedMediaType)
		return
	}

	imageURL, err := uploadImageToSupabase(io.MultiReader(bytes.NewReader(imageHeader), file), contentType)
	if err != nil {
		log.Printf("Error uploading image chat file: %v", err)
		sendResponse(w, "Unable to upload image", http.StatusBadGateway)
		return
	}

	if err := addImageChatMessage(conn, ImageChatMessage{User: user, ImageURL: imageURL, Timestamp: time.Now().Unix()}); err != nil {
		log.Printf("Error saving image chat message: %v", err)
		sendResponse(w, "Unable to save image message", http.StatusInternalServerError)
		return
	}
	sendResponse(w, "success", http.StatusOK)
}

func incrementUserCount(conn redis.Conn, url string, ip string) {
	// Add user IP to the set for the URL
	_, err := conn.Do("SADD", fmt.Sprintf("user_set:%s", url), ip)
	if err != nil {
		log.Printf("Error adding IP to set for %s: %v", url, err)
	}

	// Set expiration for the URL user set
	_, err = conn.Do("EXPIRE", fmt.Sprintf("user_set:%s", url), 60) // Expire in 60 seconds
	if err != nil {
		log.Printf("Error setting expiration for user set for %s: %v", url, err)
	}
}

func getUserCount(conn redis.Conn, url string) (int, error) {
	count, err := redis.Int(conn.Do("SCARD", fmt.Sprintf("user_set:%s", url)))
	if err != nil {
		return 0, err
	}
	return count, nil
}

func sendRawJSONResponse(w http.ResponseWriter, rawJSON string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	// Fprint, not Fprintf: the payload holds user text, and a "%" in it would be read as a format verb
	fmt.Fprint(w, rawJSON)
}

func sendResponse(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	responseMessage := map[string]interface{}{
		"data": message,
	}
	jsonString, err := json.Marshal(responseMessage)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		fmt.Fprintf(w, `{"data":"error sending response"}`)
	}
	fmt.Fprint(w, string(jsonString))
}

func getClientIP(r *http.Request) string {
	// Check the X-Forwarded-For header for the client IP
	xForwardedFor := r.Header.Get("X-Forwarded-For")
	if xForwardedFor != "" {
		// Extract the first IP address in the list
		ip := xForwardedFor
		if idx := strings.Index(ip, ","); idx != -1 {
			ip = ip[:idx]
		}
		return strings.TrimSpace(ip)
	}

	// Fallback to RemoteAddr if X-Forwarded-For is not present
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return ""
	}
	return ip
}

func setPreflighHeader(w http.ResponseWriter, r *http.Request) bool {
	origin := r.Header.Get("Origin")

	allowedOrigins := map[string]bool{
		"https://tools.typinks.com": true,
		"http://localhost:4321":     true,
	}

	if !allowedOrigins[origin] {
		sendResponse(w, "Theobroma cacao", http.StatusForbidden)
		return false
	}

	w.Header().Set("Access-Control-Allow-Origin", origin)

	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return false
	}

	return true
}

// Function to check if a URL is allowed
func isURLAllowed(url string) bool {
	for _, allowedURL := range allowedURLs {
		if url == allowedURL || url == allowedURL+"/" {
			return true
		}
	}
	return false
}

func Handler(w http.ResponseWriter, r *http.Request) {
	if !setPreflighHeader(w, r) {
		return
	}

	// Get Redis address and password from environment variables
	redisAddress := os.Getenv("REDIS_ADDRESS")
	redisPassword := os.Getenv("REDIS_PASSWORD")
	redisUsername := os.Getenv("REDIS_USERNAME")

	conn, err := redis.Dial("tcp", redisAddress, redis.DialUsername(redisUsername), redis.DialPassword(redisPassword))
	if err != nil {
		sendResponse(w, "redis connection failed", http.StatusBadRequest)
		return
	}
	defer conn.Close()

	ip := getClientIP(r)
	if ip == "" {
		sendResponse(w, "beep beep beep", http.StatusInternalServerError)
		return
	}

	switch r.URL.Path {
	case "/api/image-chat/messages":
		if r.Method != http.MethodGet {
			sendResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		messages, err := getImageChatMessages(conn)
		if err != nil {
			sendResponse(w, "Failed to retrieve image chat logs", http.StatusInternalServerError)
			return
		}
		imageJSON, err := json.Marshal(messages)
		if err != nil {
			sendResponse(w, "Failed to process image chat logs", http.StatusInternalServerError)
			return
		}
		sendRawJSONResponse(w, string(imageJSON), http.StatusOK)
		return

	case "/api/image-chat/message":
		if r.Method != http.MethodPost {
			sendResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		handleImageChatUpload(w, r, conn)
		return

	case "/api/image-chat/delete":
		if r.Method != http.MethodPost {
			sendResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		handleImageChatDelete(w, r, conn)
		return

	case "/api/suggestions":
		if r.Method != http.MethodGet {
			sendResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		suggestions, err := getSuggestions(conn)
		if err != nil {
			log.Printf("Error reading suggestions: %v", err)
			sendResponse(w, "Failed to retrieve suggestions", http.StatusInternalServerError)
			return
		}
		suggestionsJSON, err := json.Marshal(suggestions)
		if err != nil {
			sendResponse(w, "Failed to process suggestions", http.StatusInternalServerError)
			return
		}
		sendRawJSONResponse(w, string(suggestionsJSON), http.StatusOK)
		return

	case "/api/suggestions/new":
		if r.Method != http.MethodPost {
			sendResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		handleSuggestionCreate(w, r, conn, ip)
		return

	case "/api/suggestions/delete":
		if r.Method != http.MethodPost {
			sendResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		handleSuggestionDelete(w, r, conn)
		return

	case "/api/count-user":
		url := r.URL.Query().Get("url")
		if url == "" {
			sendResponse(w, "falta al URL", http.StatusBadRequest)
			return
		}

		if !isURLAllowed(url) {
			sendResponse(w, "no no no", http.StatusForbidden)
			return
		}

		incrementUserCount(conn, url, ip)
		count, err := getUserCount(conn, url)
		if err != nil {
			sendResponse(w, `{"count":1}`, http.StatusBadRequest)
			return
		}
		sendResponse(w, fmt.Sprintf(`{"count":%d}`, count), http.StatusOK)
		return
	case "/api/chat/messages":
		if r.Method != http.MethodGet {
			sendResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		rawMessages, err := getChatMessages(conn)
		if err != nil {
			sendResponse(w, "Failed to retrieve chat logs", http.StatusInternalServerError)
			return
		}

		uiMessages := make([]ChatUIData, 0, len(rawMessages))
		for _, rawMsg := range rawMessages {
			var fullMsg ChatMessage

			// Unmarshal the full Redis JSON string into the large struct
			if err := json.Unmarshal([]byte(rawMsg), &fullMsg); err != nil {
				// Log the error but skip broken messages so the API doesn't crash
				log.Printf("Error unmarshaling chat message: %v", err)
				continue
			}

			// Copy over only what the UI needs
			uiMessages = append(uiMessages, ChatUIData{
				User:      fullMsg.User,
				Message:   fullMsg.Message,
				Timestamp: fullMsg.Timestamp,
			})
		}

		cleanJSONBytes, err := json.Marshal(uiMessages)
		if err != nil {
			sendResponse(w, "Failed to process payload", http.StatusInternalServerError)
			return
		}

		sendRawJSONResponse(w, string(cleanJSONBytes), http.StatusOK)
		return

	case "/api/chat/message":
		if r.Method != http.MethodPost {
			sendResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var chatMsg ChatMessage
		err := json.NewDecoder(r.Body).Decode(&chatMsg)
		if err != nil || chatMsg.Message == "" {
			sendResponse(w, "Invalid message content", http.StatusBadRequest)
			return
		}

		if !isUserAllowed(chatMsg.User) {
			sendResponse(w, "quién eres?", http.StatusForbidden)
			return
		}

		chatMsg.IP = ip
		chatMsg.Timestamp = time.Now().Unix()

		// Re-encode object into compact single-line JSON string to store inside Redis list
		msgBytes, err := json.Marshal(chatMsg)
		if err != nil {
			sendResponse(w, "Internal marshal failure", http.StatusInternalServerError)
			return
		}

		err = addChatMessage(conn, string(msgBytes))
		if err != nil {
			log.Printf("Error saving message: %v", err)
			sendResponse(w, "Failed to save message", http.StatusInternalServerError)
			return
		}

		sendResponse(w, "success", http.StatusOK)
		return

	default:
		sendResponse(w, "ha ha", http.StatusNotFound)
	}
}
