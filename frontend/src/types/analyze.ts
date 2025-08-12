export type AnalysisResult = {
	url: string;
	htmlVersion?: string;
	pageTitle?: string;
	headings?: Record<string, number>;
	internalLinks?: number;
	externalLinks?: number;
	inaccessibleLinks?: number;
	hasLoginForm?: boolean;
};

export type SearchHistory = {
	id: string;
	url: string;
	result?: AnalysisResult;
	created_at?: any;
};
