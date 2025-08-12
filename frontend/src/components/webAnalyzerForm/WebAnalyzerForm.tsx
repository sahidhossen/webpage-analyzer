import { useState } from "react";
import { Search, Loader } from "lucide-react";

type IProps = {
	onHandleSubmit: (url: string) => void;
	loading: boolean;
};

export const WebpageAnalyzerForm = ({ loading, onHandleSubmit }: IProps) => {
	const [url, setUrl] = useState("");
	const handleSubmit = async (e: React.MouseEvent<HTMLButtonElement> | React.KeyboardEvent<HTMLInputElement>) => {
		if (e) e.preventDefault();
		if (!url.trim()) return;
		onHandleSubmit(url);
	};

	return (
		<div className="mb-10">
			<div className="flex flex-col sm:flex-row gap-4">
				<div className="flex-1 relative">
					<Search className="absolute left-4 top-1/2 transform -translate-y-1/2 text-gray-400 w-5 h-5" />
					<input
						type="url"
						value={url}
						onChange={(e) => setUrl(e.target.value)}
						onKeyDown={(e: React.KeyboardEvent<HTMLInputElement>) => e.key === "Enter" && handleSubmit(e)}
						placeholder="Enter webpage URL (e.g., https://example.com)"
						className="w-full pl-12 pr-4 py-4 border-2 border-gray-200 rounded-2xl focus:border-purple-500 focus:ring-0 outline-none transition-all duration-300 text-lg shadow-lg focus:shadow-xl focus:-translate-y-0.5"
					/>
				</div>
				<button
					onClick={handleSubmit}
					disabled={loading}
					className="px-8 py-4 bg-gradient-to-r from-purple-600 to-blue-600 text-white font-semibold rounded-2xl hover:shadow-lg hover:-translate-y-0.5 transition-all duration-300 disabled:opacity-50 disabled:cursor-not-allowed disabled:transform-none flex items-center justify-center gap-2 min-w-[140px]"
				>
					{loading ? (
						<>
							<Loader className="w-5 h-5 animate-spin" />
							Analyzing...
						</>
					) : (
						<>
							<Search className="w-5 h-5" />
							Analyze
						</>
					)}
				</button>
			</div>
		</div>
	);
};
