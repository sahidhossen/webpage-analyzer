
## Assumptions & Decisions
* ✅ A simple monolithic with a clean and modular backend-server.
* ✅ The Service-Repository pattern was implemented to ensure a clean separation of concerns, making the code modular and testable.
* ✅ Established basic configuration management via environment variables for flexible deployments.
* ✅ Implemented graceful shutdowns handling SIGINT/SIGTERM signals to ensure clean termination and completion of in-flight requests
* ✅ Link accessibility checked with fix number of concurrent HTTP HEAD/GET requests, marking inaccessible links but continuing analysis
* ✅ Login form detection is heuristic-based, looking for forms with both username-like and password fields.
* ✅ The logic for internal vs. external links normalizes hostnames (e.g., removing `www.`) for accurate classification.
* ✅ URLs without `http://` or `https://` scheme are considered invalid.
* ✅ Errors during link checking do not stop the analysis but mark links as inaccessible.
* ✅ The database used is SQLite for simplicity; suitable for prototyping and small workloads.
* ✅ The frontend is minimalistic, focusing on functionality and clear presentation.
* ✅ Environment variables are loaded from `.env` files and supported via Docker Compose.
* ✅ Developed backend unit tests with proper mocked service and repositories.
* ✅ Created `Makefile` to automate build, run, linting and formatting.
* ✅ Dockerfile uses a multi-stage build with a Makefile-driven build step.

---

## Possible Improvements

* **Rate Limiting:** Protect API from abuse.
* **Advanced HTML parsing:** Add checks for meta tags and basic accessibility (WCAG) compliance.
* **Caching:** Cache previous analyses to reduce repeated fetches.
* **Testing:** Increase test coverage and add integration tests.
* **Logging & Monitoring:** Centralized logging, metrics, and alerts.
* **Deployment:** Setup CI/CD pipelines for automatic builds and deploys.
* **Security:** Sanitize user input and handle edge cases for URL parsing.
* **Database:** Use more robust DB like PostgreSQL for scalability.
* **Frontend UI:** More polished UI with better error handling and results visualization.

