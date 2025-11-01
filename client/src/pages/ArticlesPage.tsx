function ArticlesPage() {
    return (
        <>
            <div className="grid grid-cols-12">
                <div className="col-start-1 col-end-13 md:col-start-2 md:col-end-12 lg:col-start-3 lg:col-end-11 flex flex-col">
                    <div className="flex flex-row-reverse gap-x-4">
                        <a
                            href="/timeline"
                            className="text-sm md:text-base !text-blue-500 transition-colors duration-300 cursor-pointer hover:!text-blue-700 p-2"
                        >
                            View Timeline
                        </a>
                        <a
                            href="/"
                            className="relative group cursor-pointer">
                            <div
                                className="absolute -inset-1 bg-gradient-to-r from-green-600 to-blue-600 rounded-lg blur opacity-25 group-hover:opacity-37 transition duration-1000 group-hover:duration-200">
                            </div>
                            <div
                                className="relative px-4 py-2 bg-white ring-1 ring-gray-900/5 rounded-lg leading-none flex items-top justify-start space-x-6 text-sm md:text-base !text-blue-500 "
                            >
                                <p className="text-sm md:text-base">Try Search</p>
                            </div>
                        </a>
                    </div>

                    <div className="mt-4">
                        <span className="text-2xl md:text-3xl">Articles</span>
                    </div>

                    <div className="flex flex-col gap-y-2 mt-4">
                        <p className="text-xs md:text-sm">Drafting the first article at the moment...</p>
                    </div>
                </div>
            </div>
        </>
    );
}

export default ArticlesPage;