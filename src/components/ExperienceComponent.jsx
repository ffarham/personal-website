function ExperienceComponent() {
    return (
    <>
        <ol className="relative border-s border-gray-500">                  
            <li className="mb-8 ms-4">
                <span className="block text-xs md:text-sm font-semibold mb-2">Graduate Software Engineer</span>
                <div className="flex flex-col gap-y-4">
                    <div className="flex flex-col gap-y-1">
                        <p className="text-xs md:text-sm font-semibold">Rotation 2</p>
                        <div className="flex flex-row text-xs md:text-sm">
                            <p>Building a new web-page for the Vanguard's onboarding journeys using Angular right now</p>
                            <p className="animate-pulse">...</p>
                        </div>
                        <p className="text-xs md:text-sm">
                            Formulated regular expressions, from ambiguous business rules, to validate the nationality identifier format of the client (accounting for every country), and developed a REST API in Java to provide these validation rules to three cross-functional teams.
                            Provided documentation of the details using confluence and swagger.
                        </p>
                        <p className="text-xs md:text-sm">
                            Upgraded a legacy Java 8 AWS ECS service to Java 21 with Spring 6 and Spring Boot 3, remediating multiple critical security vulnerabilities and addressing dependency conflicts with internal libraries in the process.
                        </p>
                        <p className="text-xs md:text-sm">
                            Contributed to several production deployments of the team's Java-based AWS ECS services to reflect changes in the business rules.
                        </p>  
                    </div>
                    <div className="flex flex-col gap-y-1">
                        <p className="text-xs md:text-sm font-semibold">Rotation 1</p>
                        <p className="text-xs md:text-sm">
                            Developed a Java-based AWS ECS service to reconcile trades reported to multiple financial regulators via a third-party.
                            The service interacts with a Windows fileshare as well as AWS: S3, Secrets Manager, and IAM.
                        </p> 
                        <p className="text-xs md:text-sm">
                            Contributed to several production deployments of the team's Java-based AWS ECS services to reflect changes in the business rules.
                        </p>  
                    </div>
                    <span className="block text-sm md:text-base font-semibold">Vanguard Asset Management</span>
                </div>
                <time className="text-xs md:text-sm font-normal leading-none text-gray-500">September 2024 - Present</time>
                <div className="absolute w-3 h-3 bg-red-700 rounded-full mt-1.5 -start-1.5 border border-stone-50"/>
            </li>
            <li className="mb-8 ms-4">
                <span className="block text-xs md:text-sm font-semibold mb-2">Graduate Teaching Assistant</span>
                <p className="text-xs md:text-sm mb-4">
                    Helped first-year Computer Science students in their Java-based labs for the Design of Information Structures module.
                    It was particularly very rewarding helping students understand recursion.
                </p>
                <span className="block text-sm md:text-base font-semibold">University of Warwick</span>
                <time className="text-xs md:text-sm font-normal leading-none text-gray-500">January 2024 - March 2024  </time>
                <div className="absolute w-3 h-3 bg-purple-800 rounded-full mt-1.5 -start-1.5 border border-stone-50"/>
            </li>
            <li className="ms-4">
                <span className="block text-xs md:text-sm font-semibold mb-2">Software Engineer Intern</span>
                <p className="text-xs md:text-sm mb-4">
                    Developed Python-based AWS Lambdas, triggered by AWS CloudWatch, to collect and store performance metrics, from multiple analytic sources in an AWS RDS for PostgreSQL instance.
                    The data fascilitated downstream tasks and long term trend analysis using Microsoft Power BI.
                </p>
                <span className="block text-sm md:text-base font-semibold">Vanguard Asset Management</span>
                <time className="text-xs md:text-sm font-normal leading-none text-gray-500">June 2023 - August 2023</time>
                <div className="absolute w-3 h-3 bg-red-700 rounded-full -start-1.5 border border-stone-50"/>
            </li>
        </ol>
    </>
    );
}

export default ExperienceComponent;