# YouTube Channel Statistics Tracker

This is a full-stack web application built to track YouTube channel statistics over time. It features a Go (Golang) backend that periodically collects data from the YouTube Data API and a React frontend (built with TypeScript and Tailwind CSS) to visualize the data.

The entire application is containerized with Docker and Docker Compose for easy setup and development.

## Features

* **Automated Data Collection:** A background worker (written in Go) polls the YouTube Data API every 15 minutes to fetch the latest channel statistics.
* **Comprehensive Metrics:** Tracks total subscribers (rounded by the API), total channel views (exact), and total public video count (exact).
* **Nightly Data Summaries:** A separate worker runs at midnight UTC every day to automatically aggregate the raw 15-minute data into a clean, daily summary (Table B). This calculates:
    * Minimum, maximum, and average subscriber count for the day.
    * The last known subscriber count at the end of the day.
    * The net daily gain in subscribers.
* **Persistent PostgreSQL Database:** All data is stored in a Postgres database, which is persisted in a Docker volume (meaning your data is safe even when containers are shut down).
* **Full Channel Management:** A dedicated "Manage Channels" page in the UI allows you to:
    * **Add Channels:** Search for channels by name or handle (e.g., `@MrBeast`) using the YouTube Search API (this costs 100 quota units).
    * **Delete Channels:** Safely remove channels. This automatically triggers a cascade delete in the database to remove all associated `metrics` and `summary` data, keeping the database clean.
* **Dynamic React Dashboard:**
    * **Table A View:** A fully paginated view of the raw `subscriber_metrics` table, allowing you to go to any page and change the number of rows displayed (10, 20, 30, 40, or 50).
    * **Table B View:** A filterable, paginated view of the `daily_channel_summary` table, perfect for long-term trend analysis.
    * **Filtering:** All data views can be filtered by channel.
* **Efficient Backend:** The Go backend is built for concurrency, allowing it to easily manage polling multiple channels.
* **Optimized Database:** The database uses efficient queries (like `DISTINCT ON` and `LIMIT/OFFSET`) and includes a powerful index (`idx_channel_metrics_pagination`) to ensure all API requests for paginated data remain fast, even with millions of rows.

## Tech Stack

* **Backend:** Go (Golang)
* **Frontend:** React (TypeScript), Tailwind CSS
* **Database:** PostgreSQL
* **Containerization:** Docker & Docker Compose

## How to Run the Application

This project is designed to be run entirely with Docker Compose.

### Prerequisites

* Docker (latest version)
* Docker Compose (latest version)

### Step 1: Clone the Repository

```bash
git clone https://github.com/your-username/your-repo-name.git
```

### Step 2: Get a YouTube Data API Key

This application **requires** a valid YouTube Data API v3 key to function.

1. Go to the [Google Cloud Console](console.cloud.google.com).
2. Create a new project.
3. Go to "APIs & Services" > "Enabled APIs & Services".
3. Click "+ ENABLE APIS AND SERVICES", search for "YouTube Data API v3", and enable it.
4. Go to "Credentials" and create a new "API Key".
5. (Recommended) Restrict your key to only be able to use the "YouTube Data API v3".

**Quota Warning**: The YouTube API has a default quota of 10,000 units per day.

* Fetching stats (our 15-min collector) costs 1 unit per channel.
* Searching for a channel (on the "Manage Channels" page) costs 100 units per search.

### Step 3: Create the Environment File

In the root of the project (the same folder as `docker-compose.yml`), create a file named `.env` (or rename the `.env.example` file provided).

Copy the following text into it, replacing the placeholder values with your own.

```
# .env file

# Credentials for PostgreSQL
DB_USER=your_postgres_user
DB_PASSWORD=your_super_secret_password

# Your YouTube API Key from Step 2
YOUTUBE_API_KEY=AIzaSy...your...key...here
```

### Step 4: Build and Run the Application

With Docker running, open a terminal in the project's root directory and run:

```bash
docker compose up -d --build
```

* `--build`: This builds the frontend and backend images for the first time.

* `-d`: This runs the containers in "detached" mode (in the background).

All three services (`postgres`, `backend`, `frontend`) will start.

### Step 5: Access the Application

The application is now running.

* **Frontend**: Open `http://localhost:3000` in your browser.
* **Backend API**: Running on `http://localhost:8080`.

### Step 6: (First Time Use) Add a Channel!

The application starts with an **empty database**. You must add a channel to start tracking.

1. Go to `http://localhost:3000/manage-channels`.
2. Type the name or handle of a channel you want to track (e.g., `@MKBHD`).
3. Click "Add".
4. The backend worker will now start collecting data for this channel on its next 15-minute cycle.

### How to Stop the Application

To stop all running containers, run this command from the project root:

```bash
docker compose down
```

(Your database data will be safe, as it is stored in the `postgres_data` volume).