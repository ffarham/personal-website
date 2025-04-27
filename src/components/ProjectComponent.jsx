function ProjectComponent() {
    return (
    <>
        <ol className="relative border-s border-gray-500">                  
            <li className=" ms-4">
                <div className="flex flex-col gap-y-4">
                    <div className="flex flex-col gap-y-1">
                        <p className="text-xs md:text-sm font-semibold">Motivation</p>
                        <p className="text-xs md:text-sm">
                            Faced with the question myself, I created a tool enabling UK graduates to make data driven decisions about their student loan repayments.
                            This project also served as a great opportunity to learn Angular for my second rotation at Vanguard, and Go for backend development.
                        </p>
                    </div>
                    <div className="flex flex-col gap-y-1">
                        <p className="text-xs md:text-sm font-semibold">Technology</p>
                        <p className="text-xs md:text-sm">
                            Developed the frontend in Angular, hosted on AWS S3 with CloudFront for HTTPS support.
                            The backend was first developed in Python using FastAPI to implement the business logic, and later ported to Go for performance and cost reasons.
                            Developed a REST API load testing tool in Go and observed a 20x performance improvement over the Python version.
                            The backend is hosted on a Digital Ocean droplet.
                        </p>
                    </div>
                    <div className="flex flex-col gap-y-1">
                        <span className="block text-sm md:text-base font-semibold">My Student Loan</span>
                        <a href="https://mystudentloan.uk" target="_blank" rel="noopener noreferrer"><div className="text-sm md:text-base text-blue-500 hover:text-blue-700 inline">https://mystudentloan.uk</div></a>
                    </div>
                </div>
                <div className="absolute w-3 h-3 bg-blue-500 rounded-full -start-1.5 border border-stone-50"/>
            </li>
        </ol>
    </>
    );
}

export default ProjectComponent;