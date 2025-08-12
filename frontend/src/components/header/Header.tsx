import { Globe } from "lucide-react";

export const Header = () => {
	return (
		<div className="text-center mb-10">
			<div className="inline-flex items-center gap-3 mb-4">
				<div className="w-12 h-12 bg-gradient-to-r from-purple-600 to-blue-600 rounded-full flex items-center justify-center">
					<Globe className="w-6 h-6 text-white" />
				</div>
				<h1 className="text-4xl font-bold bg-gradient-to-r from-purple-600 to-blue-600 bg-clip-text text-transparent">
					Webpage Analyzer
				</h1>
			</div>
			<p className="text-gray-600 text-lg">
				Analyze any webpage to get detailed insights about its structure and content
			</p>
		</div>
	);
};
