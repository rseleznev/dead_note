package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
)

const (
	symsStub50 string = "testtesttesttesttesttesttesttesttesttesttesttestte"
	symsStub300 string = "testtesttesttesttesttesttesttesttesttesttesttesttetesttesttesttesttesttesttesttesttesttesttesttesttetesttesttesttesttesttesttesttesttesttesttesttesttetesttesttesttesttesttesttesttesttesttesttesttesttetesttesttesttesttesttesttesttesttesttesttesttesttetesttesttesttesttesttesttesttesttesttesttesttestte"
	symsStub2000 string = "testtesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttestesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttestesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttestesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttestesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttestesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttestesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttestesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttestesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttesttest"
	imageFormStart string = "------WebKitFormBoundaryly8Y9LGTN0b0mtcm\nContent-Disposition: form-data; name=\"image\"; filename=\"cat.jpg\"\nContent-Type: image/jpeg\n\n"
	imageFormEnd string = "\n------WebKitFormBoundaryly8Y9LGTN0b0mtcm--"
)

var (
	email string
	password string
	token string = "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ0b2tlbl92ZXJzaW9uIjoxLCJpc3MiOiJiYWxhbmNlIiwic3ViIjoiNTciLCJleHAiOjE3OTY2Njc1NTUsImlhdCI6MTc5NjU4MTE1NX0.FxVbVEJIBrxaF85whQf76OH_jd--RZlqrWH8f0fmHN0"
	
	projectId int // = 46

	runsMade int
	requestsMade int
	tokenRefreshesMade int
	pauseTimeIncreasesMade int
	errorsOccurred int
	
	pauseTime time.Duration = time.Minute * 1
)

type LoginRequest struct {
	Email string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type CreateProjectRequest struct {
	Name string `json:"name"`
	Description string `json:"description"`
	Privacy string `json:"privacy"`
	Status string `json:"status"`
	Slots []Slot `json:"slots"`
}

type CreateProjectResponse struct  {
	Project Project `json:"project"`
	Slots []Slot `json:"slots"`
}

type Project struct {
	Id int `json:"id"`
	Name string `json:"name"`
	Description string `json:"description"`
	OwnerId int `json:"ownerID"`
	Privacy string `json:"privacy"`
	Status string `json:"status"`
	CreatedAt string `json:"creatAt"`
}

type Slot struct {
	Id int `json:"id"`
	ProjectId int `json:"projectID"`
	Name string `json:"name"`
	Role string `json:"rolle"`
	Description string `json:"description"`
	StackId []int `json:"stackID"`
	UserId *int `json:"userID"`
	Status string `json:"status"`
	CreatedAt string `json:"creatAt"`
}

type CreateProjectMessageRequest struct {
	Text string `json:"text"`
	ClientId string `json:"clientID"`
}

type MetricsResponse struct {
	RunsMade int `json:"runsMade"`
	RequestsMade int `json:"requestsMade"`
	TokenRefreshesMade int `json:"tokenRefreshesMade"`
	PauseTimeIncreasesMade int `json:"pauseTimeIncreasesMade"`
	ErrorsOccurred int `json:"errorsOccurred"`
}

func main() {
	if (len(os.Args) < 3) {
		fmt.Fprintf(os.Stderr, "%s ERROR: not enough params \n", time.Now().Format(time.DateTime))
		os.Exit(1)
	}
	email = os.Args[1]
	password = os.Args[2]

	http.HandleFunc("/metrics", metricsHandler)
	fmt.Fprintf(os.Stdout, "%s INFO: metrics handler up \n", time.Now().Format(time.DateTime))
	
	login()
	run()
}

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	if (r.RemoteAddr != "127.0.0.1:") {
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprintf(os.Stdout, "%s INFO: metrics: got unexpected request from %s \n", time.Now().Format(time.DateTime), r.RemoteAddr)
		return
	}
	if (r.Method != "GET") {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(os.Stdout, "%s INFO: metrics: got unexpected request method %s \n", time.Now().Format(time.DateTime), r.Method)
		return
	}

	response := MetricsResponse{
		RunsMade: runsMade,
		RequestsMade: requestsMade,
		TokenRefreshesMade: tokenRefreshesMade,
		PauseTimeIncreasesMade: pauseTimeIncreasesMade,
		ErrorsOccurred: errorsOccurred,
	}
	data, err := json.Marshal(&response)
	if (err != nil) {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(os.Stderr, "%s ERROR: metrics: failed to serialize response \n", time.Now().Format(time.DateTime))
		errorsOccurred++
		return
	}
	w.Write(data)
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(os.Stdout, "%s INFO: metrics: served request \n", time.Now().Format(time.DateTime))
}

func login() {
	l := LoginRequest{
		Email: email,
		Password: password,
	}
	loginData, err := json.Marshal(&l)
	if (err != nil) {
		fmt.Fprintf(os.Stderr, "%s ERROR: login: failed loginData json.Marshal() \n", time.Now().Format(time.DateTime))
		os.Exit(1)
	}

	resp, err := http.Post("https://www.nota-app.dev/user/auth", "application/json", bytes.NewBuffer(loginData))
	if (err != nil) {
		fmt.Fprintf(os.Stderr, "%s ERROR: login: failed http.Post() \n", time.Now().Format(time.DateTime))
		os.Exit(1)
	}
	if (resp.StatusCode != 200) {
		fmt.Fprintf(os.Stderr, "%s ERROR: login: bad status code: %d \n", time.Now().Format(time.DateTime), resp.StatusCode)
		os.Exit(1)
	}

	buf, err := io.ReadAll(resp.Body)
	if (err != nil) {
		fmt.Fprintf(os.Stderr, "%s ERROR: login: failed io.ReadAll() \n", time.Now().Format(time.DateTime))
		os.Exit(1)
	}
	var respData LoginResponse
	err = json.Unmarshal(buf, &respData)
	if (err != nil) {
		fmt.Fprintf(os.Stderr, "%s ERROR: login: failed json.Unmarshal() \n", time.Now().Format(time.DateTime))
		os.Exit(1)
	}
	setToken(respData.Token)
	tokenRefreshesMade++
	fmt.Fprintf(os.Stdout, "%s INFO: login: token refreshed \n", time.Now().Format(time.DateTime))
}

func run() {
	// project
	request := CreateProjectRequest{
		Name: symsStub50,
		Description: symsStub300,
		Privacy: "private",
		Status: "draft",
		Slots: []Slot{
			{
				Name: symsStub50,
				Role: "DevOps",
				Description: symsStub300,
				StackId: []int{15, 18, 20, 103, 118, 126},
			},
		},
	}
	createProjectData, err := json.Marshal(&request)
	if (err != nil) {
		fmt.Fprintf(os.Stderr, "%s ERROR: run: failed createProjectData json.Marshal() \n", time.Now().Format(time.DateTime))
		os.Exit(1)
	}

	// message
	message := CreateProjectMessageRequest{
		Text: symsStub2000,
		ClientId: uuid.New().String(),
	}
	writeMessageData, err := json.Marshal(&message)
	if (err != nil) {
		fmt.Fprintf(os.Stderr, "%s ERROR: run: failed writeMessageData json.Marshal() \n", time.Now().Format(time.DateTime))
		os.Exit(1)
	}

	// image
	file, err := os.Open("generated_img.jpg")
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s ERROR: run: failed image os.Open() \n", time.Now().Format(time.DateTime))
		os.Exit(1)
	}
	image := make([]byte, 3 << 20 + 175)
	var i int = 0;
	n := copy(image, []byte(imageFormStart))
	i += n
	n, err = file.Read(image[i:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s ERROR: run: failed image file.Read() \n", time.Now().Format(time.DateTime))
		os.Exit(1)
	}
	i += n;
	n = copy(image[i:], []byte(imageFormEnd))
	i += n;

	for j := 0; j < 1; j++ {
		createProject(createProjectData)
		writeMessage(writeMessageData)
		uploadImage(image[:i])
		uploadImage(image[:i])
		uploadImage(image[:i])

		runsMade++
		fmt.Fprintf(os.Stdout, "%s INFO: run: made a run \n", time.Now().Format(time.DateTime))
		time.Sleep(pauseTime)
	}
}

func createProject(data []byte) {
	var req *http.Request
	var resp *http.Response
	var err error
	for {
		req, err = http.NewRequest("POST", "https://www.nota-app.dev/project", bytes.NewBuffer(data))
		if (err != nil) {
			fmt.Fprintf(os.Stderr, "%s ERROR: createProject: failed http.NewRequest() \n", time.Now().Format(time.DateTime))
			os.Exit(1)
		}

		req.Header.Add("Authorization", getToken())
		httpClient := http.Client{}
		resp, err = httpClient.Do(req)
		if (err != nil) {
			fmt.Fprintf(os.Stderr, "%s ERROR: createProject: failed httpClient.Do() \n", time.Now().Format(time.DateTime))
			os.Exit(1)
		}
		if (resp.StatusCode != 401) {
			fmt.Fprintf(os.Stdout, "%s INFO: createProject: refreshing token... \n", time.Now().Format(time.DateTime))
			errorsOccurred++
			login()
			continue
		}
		if (resp.StatusCode != 200) {
			if (resp.StatusCode == 429) {
				fmt.Fprintf(os.Stdout, "%s INFO: createProject: increasing pause time... \n", time.Now().Format(time.DateTime))
				errorsOccurred++
				pauseTime += time.Minute * 5
				pauseTimeIncreasesMade++
				time.Sleep(pauseTime)
				continue
			}
			fmt.Fprintf(os.Stderr, "%s ERROR: createProject: bad status code: %d \n", time.Now().Format(time.DateTime), resp.StatusCode)
			os.Exit(1)
		}

		break
	}

	buf, err := io.ReadAll(resp.Body)
	if (err != nil) {
		fmt.Fprintf(os.Stderr, "%s ERROR: createProject: failed io.ReadAll() \n", time.Now().Format(time.DateTime))
		os.Exit(1)
	}
	var respData CreateProjectResponse
	err = json.Unmarshal(buf, &respData)
	if (err != nil) {
		fmt.Fprintf(os.Stderr, "%s ERROR: createProject: failed json.Unmarshal() \n", time.Now().Format(time.DateTime))
		os.Exit(1)
	}
	projectId = respData.Project.Id

	req.Body.Close()
	resp.Body.Close()
	requestsMade++
}

func writeMessage(data []byte) {
	var req *http.Request
	var resp *http.Response
	var err error
	for {
		req, err = http.NewRequest("POST", fmt.Sprintf("https://www.nota-app.dev/project/%d/messages", projectId), bytes.NewBuffer(data))
		if (err != nil) {
			fmt.Fprintf(os.Stderr, "%s ERROR: writeMessage: failed http.NewRequest() \n", time.Now().Format(time.DateTime))
			os.Exit(1)
		}

		req.Header.Add("Authorization", getToken())
		httpClient := http.Client{}
		resp, err = httpClient.Do(req)
		if (err != nil) {
			fmt.Fprintf(os.Stderr, "%s ERROR: writeMessage: failed httpClient.Do() \n", time.Now().Format(time.DateTime))
			os.Exit(1)
		}
		if (resp.StatusCode != 401) {
			fmt.Fprintf(os.Stdout, "%s INFO: writeMessage: refreshing token... \n", time.Now().Format(time.DateTime))
			errorsOccurred++
			login()
			continue
		}
		if (resp.StatusCode != 200) {
			if (resp.StatusCode == 429) {
				fmt.Fprintf(os.Stdout, "%s INFO: writeMessage: increasing pause time... \n", time.Now().Format(time.DateTime))
				errorsOccurred++
				pauseTime += time.Minute * 5
				pauseTimeIncreasesMade++
				time.Sleep(pauseTime)
				continue
			}
			fmt.Fprintf(os.Stderr, "%s ERROR: writeMessage: bad status code: %d \n", time.Now().Format(time.DateTime), resp.StatusCode)
			os.Exit(1)
		}

		break
	}

	req.Body.Close()
	resp.Body.Close()
	requestsMade++
}

func uploadImage(data []byte) {
	var req *http.Request
	var resp *http.Response
	var err error
	for {
		req, err = http.NewRequest("POST", fmt.Sprintf("https://www.nota-app.dev/project/%d/images", projectId), bytes.NewBuffer(data))
		if (err != nil) {
			fmt.Fprintf(os.Stderr, "%s ERROR: uploadImage: failed http.NewRequest() \n", time.Now().Format(time.DateTime))
			os.Exit(1)
		}

		req.Header.Add("Authorization", getToken())
		req.Header.Add("Content-Type", "multipart/form-data; boundary=----WebKitFormBoundaryly8Y9LGTN0b0mtcm")
		httpClient := http.Client{}
		resp, err = httpClient.Do(req)
		if (err != nil) {
			fmt.Fprintf(os.Stderr, "%s ERROR: uploadImage: failed httpClient.Do() \n", time.Now().Format(time.DateTime))
			os.Exit(1)
		}
		if (resp.StatusCode != 401) {
			fmt.Fprintf(os.Stdout, "%s INFO: uploadImage: refreshing token... \n", time.Now().Format(time.DateTime))
			errorsOccurred++
			login()
			continue
		}
		if (resp.StatusCode != 201) {
			if (resp.StatusCode == 429) {
				fmt.Fprintf(os.Stdout, "%s INFO: uploadImage: increasing pause time... \n", time.Now().Format(time.DateTime))
				errorsOccurred++
				pauseTime += time.Minute * 5
				pauseTimeIncreasesMade++
				time.Sleep(pauseTime)
				continue
			}
			fmt.Fprintf(os.Stderr, "%s ERROR: uploadImage: bad status code: %d \n", time.Now().Format(time.DateTime), resp.StatusCode)
			os.Exit(1)
		}

		break
	}

	req.Body.Close()
	resp.Body.Close()
	requestsMade++
}

func getToken() string {
	return token
}

func setToken(t string) {
	token = t
}