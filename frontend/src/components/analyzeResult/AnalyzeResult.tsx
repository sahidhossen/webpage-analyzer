import { FileText, Hash, Link, Shield, CheckCircle, XCircle } from "lucide-react";
import type { AnalysisResult } from "../../types/analyze";

type IProps = {
	results: AnalysisResult;
	url: string;
};

export const AnalyzeResult = ({ results, url }: IProps) => {
	const getHeadingEntries = () => {
		if (!results?.headings) return [];
		return Object.entries(results.headings)
			.filter(([_, count]: any) => count > 0)
			.map(([level, count]) => ({ level: level.toUpperCase(), count }));
	};

	return (
		<div className="animate-in slide-in-from-bottom-4 duration-700">
			<div className="flex items-center gap-4 mb-8 p-6 bg-green-50 border border-green-200 rounded-xl">
				<CheckCircle className="w-8 h-8 text-green-600 flex-shrink-0" />
				<div>
					<h2 className="text-xl font-semibold text-gray-800">Analysis Complete</h2>
					<p className="text-green-700 text-sm break-all">{url}</p>
				</div>
			</div>

			<div className="grid grid-cols-1 md:grid-cols-2 gap-6">
				<div className="bg-white p-6 rounded-xl shadow-lg border border-gray-100 hover:shadow-xl hover:-translate-y-1 transition-all duration-300">
					<div className="flex items-center gap-3 mb-4">
						<div className="w-10 h-10 bg-gradient-to-r from-orange-500 to-red-500 rounded-full flex items-center justify-center">
							<FileText className="w-5 h-5 text-white" />
						</div>
						<h3 className="text-lg font-semibold text-gray-800">HTML Version</h3>
					</div>
					<p className="text-2xl font-bold text-gray-700">{results.htmlVersion}</p>
				</div>

				<div className="bg-white p-6 rounded-xl shadow-lg border border-gray-100 hover:shadow-xl hover:-translate-y-1 transition-all duration-300">
					<div className="flex items-center gap-3 mb-4">
						<div className="w-10 h-10 bg-gradient-to-r from-blue-500 to-purple-500 rounded-full flex items-center justify-center">
							<FileText className="w-5 h-5 text-white" />
						</div>
						<h3 className="text-lg font-semibold text-gray-800">Page Title</h3>
					</div>
					<p className="text-gray-700 leading-relaxed">{results.pageTitle}</p>
				</div>

				<div className="bg-white p-6 rounded-xl shadow-lg border border-gray-100 hover:shadow-xl hover:-translate-y-1 transition-all duration-300">
					<div className="flex items-center gap-3 mb-4">
						<div className="w-10 h-10 bg-gradient-to-r from-green-500 to-teal-500 rounded-full flex items-center justify-center">
							<Hash className="w-5 h-5 text-white" />
						</div>
						<h3 className="text-lg font-semibold text-gray-800">Heading Structure</h3>
					</div>
					<div className="space-y-3">
						{getHeadingEntries().length > 0 ? (
							getHeadingEntries().map(({ level, count }: any) => (
								<div key={level} className="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
									<span className="font-semibold text-purple-600">{level}</span>
									<span className="bg-purple-600 text-white px-3 py-1 rounded-full text-sm font-semibold">{count}</span>
								</div>
							))
						) : (
							<p className="text-gray-500 text-center py-4">No headings found</p>
						)}
					</div>
				</div>

				<div className="bg-white p-6 rounded-xl shadow-lg border border-gray-100 hover:shadow-xl hover:-translate-y-1 transition-all duration-300">
					<div className="flex items-center gap-3 mb-4">
						<div className="w-10 h-10 bg-gradient-to-r from-indigo-500 to-purple-500 rounded-full flex items-center justify-center">
							<Link className="w-5 h-5 text-white" />
						</div>
						<h3 className="text-lg font-semibold text-gray-800">Link Analysis</h3>
					</div>
					<div className="grid grid-cols-2 gap-4 mb-4">
						<div className="text-center p-4 bg-blue-50 rounded-lg">
							<div className="text-2xl font-bold text-blue-600">{results.internalLinks}</div>
							<div className="text-sm text-gray-600 mt-1">Internal Links</div>
						</div>
						<div className="text-center p-4 bg-green-50 rounded-lg">
							<div className="text-2xl font-bold text-green-600">{results.externalLinks}</div>
							<div className="text-sm text-gray-600 mt-1">External Links</div>
						</div>
					</div>
					<div className="text-center p-4 bg-red-50 rounded-lg">
						<div className="text-2xl font-bold text-red-600">{results.inaccessibleLinks}</div>
						<div className="text-sm text-gray-600 mt-1">Inaccessible Links</div>
					</div>
				</div>

				<div className="bg-white p-6 rounded-xl shadow-lg border border-gray-100 hover:shadow-xl hover:-translate-y-1 transition-all duration-300 md:col-span-2">
					<div className="flex items-center gap-3 mb-4">
						<div className="w-10 h-10 bg-gradient-to-r from-red-500 to-pink-500 rounded-full flex items-center justify-center">
							<Shield className="w-5 h-5 text-white" />
						</div>
						<h3 className="text-lg font-semibold text-gray-800">Login Form Detection</h3>
					</div>
					<div
						className={`flex items-center justify-center gap-3 p-6 rounded-xl ${
							results.hasLoginForm ? "bg-green-50 border border-green-200" : "bg-red-50 border border-red-200"
						}`}
					>
						{results.hasLoginForm ? (
							<>
								<CheckCircle className="w-6 h-6 text-green-600" />
								<span className="text-lg font-semibold text-green-700">Login form detected</span>
							</>
						) : (
							<>
								<XCircle className="w-6 h-6 text-red-600" />
								<span className="text-lg font-semibold text-red-700">No login form found</span>
							</>
						)}
					</div>
				</div>
			</div>
		</div>
	);
};
