🐊 Gator — An RSS Feed Aggregator CLI

Gator is a command-line tool for aggregating RSS feeds.  
With Gator, you can:

- Add RSS feeds from across the internet  
- Store posts in a PostgreSQL database  
- Follow and unfollow RSS feeds added by others  
- View summaries of aggregated posts directly in the terminal, with links to the full content  

---

## 📦 Requirements

Before you begin, make sure you have the following installed:

- [Go](https://go.dev/dl/) (1.21+ recommended)  
- [PostgreSQL](https://www.postgresql.org/download/) (14+ recommended)

---

## ⚙️ Installation

Clone this repository:

```bash
git clone https://github.com/chumaachike/gatorproject.git
cd gatorproject
```

Install the gator CLI:

```bash
go install
```

Verify installation:
```bash 
gator --help
```
🛠️ Configuration
Gator uses a configuration file (.gatorconfig.json) in your home directory.
Create the file with the following contents:
```bash
{
  "db_url": "postgres://<user>:<password>@localhost:5432/<dbname>?sslmode=disable"
}
```

Replace <user>, <password>, and <dbname> with your PostgreSQL credentials.

## Usage

Create a new user:

```bash
gator register <name>
```

Add a feed:

```bash
gator addfeed <url>
```

Start the aggregator:

```bash
gator agg 30s
```

View the posts:

```bash
gator browse [limit]
```

There are a few other commands you'll need as well:

- `gator login <name>` - Log in as a user that already exists
- `gator users` - List all users
- `gator feeds` - List all feeds
- `gator follow <url>` - Follow a feed that already exists in the database
- `gator unfollow <url>` - Unfollow a feed that already exists in the database