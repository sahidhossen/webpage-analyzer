import { AnalyzeResult, Header, WebpageAnalyzerForm } from "./components";
import { useState } from "react";
import { Loader } from "lucide-react";
import { apiClient } from "./lib/apiClient";
import type { AnalysisResult } from "./types/analyze";

type APIResponse = {
	data?: AnalysisResult;
	message?: string;
	success?: boolean;
	error?: any;
};

export default function App() {
	const [loading, setLoading] = useState(false);
	const [url, setUrl] = useState("");
	const [results, setResults] = useState<any>(null);
	const [error, setError] = useState("");

	const analyzeWebpage = async (url: string) => {
		const result = await apiClient<APIResponse>("/api/v1/analyze", { method: "POST", body: { url } });
		if (result && result?.success === true) {
			return result.data;
		} else {
			const completeMessage = result?.message + ". " + result?.error?.details;
			throw new Error(completeMessage);
		}
	};

	const handleSubmit = async (url: string) => {
		setError("");
		setResults(null);
		setLoading(true);
		setUrl(url);
		try {
			const data = await analyzeWebpage(url);
			setResults(data);
		} catch (err: any) {
			setError(err.message ?? "Failed to analyze webpage. Please check the URL and try again.");
		} finally {
			setLoading(false);
		}
	};

	return (
		<div className="min-h-screen bg-gradient-to-br from-purple-600 via-blue-600 to-indigo-700 flex items-center justify-center p-4">
			<div className="w-full max-w-4xl bg-white/95 backdrop-blur-xl rounded-3xl shadow-2xl p-6 md:p-10">
				<Header />
				<WebpageAnalyzerForm onHandleSubmit={handleSubmit} loading={loading} />

				{error && <div className="mb-8 p-4 bg-red-50 border border-red-200 rounded-xl text-red-700">{error}</div>}

				{loading && (
					<div className="text-center py-16">
						<div className="inline-flex items-center justify-center w-16 h-16 bg-gradient-to-r from-purple-600 to-blue-600 rounded-full mb-4">
							<Loader className="w-8 h-8 text-white animate-spin" />
						</div>
						<p className="text-xl font-semibold text-gray-700 mb-2">Analyzing webpage...</p>
						<p className="text-gray-500">This may take a few moments</p>
					</div>
				)}
				{results && !loading && <AnalyzeResult results={results} url={url} />}
			</div>
		</div>
	);
}
