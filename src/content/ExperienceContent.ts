import { VanguardConfig, UniOfWarwickConfig } from "../config/organisations";
import { ContentAtom, ContentCompound, ContentMolecule, Paragraph } from "../types/content";

export const getExperienceContent = () => {
    
    return [
        {
            bgColour: VanguardConfig.bgColour,
            heading: VanguardConfig.name,
            subheading: "September 2024 - Present",
            molecules: [
                {
                    heading: "Graduate Software Engineer",
                    subheading: "",
                    atoms: [
                        {
                            heading: "Rotation 2",
                            paragraphs: [
                                {
                                    content: [
                                        "Collaborating with a senior engineer to develop a new web-page for the Vanguard UK Personal Investor onboarding journeys using Angular right now."
                                    ]
                                } as Paragraph,
                                {
                                    content: [
                                        "Formulated regular expressions, from ambiguous business rules, to validate the nationality identifier format of the client (accounting for every country), and developed a REST API in Java to provide these validation rules to three cross-functional teams.",
                                        " Provided documentation of the details using confluence and swagger."
                                    ]
                                } as Paragraph,
                                {
                                    content: [
                                        "Upgraded a legacy Java 8 AWS ECS service to Java 21 with Spring 6 and Spring Boot 3, remediating multiple critical security vulnerabilities and addressing dependency conflicts with internal libraries in the process."
                                    ]
                                } as Paragraph,
                                {
                                    content: [
                                        "Contributed to several production deployments of the team's Java-based AWS ECS services to reflect changes in the business rules."
                                    ]
                                } as Paragraph
                            ],
                            context: "",
                            embedding: []
                        } as ContentAtom,
                        {
                            heading: "Rotation 1",
                            paragraphs: [
                                {
                                    content: [
                                        "Developed a Java-based AWS ECS service to reconcile trades reported to multiple financial regulators via a third-party.",
                                        " The service interacts with a Windows fileshare as well as AWS: S3, Secrets Manager, and IAM."
                                    ]
                                } as Paragraph,
                                {
                                    content: [
                                        "Contributed to several production deployments of the team's Java-based AWS ECS services to reflect changes in the business rules."
                                    ]
                                } as Paragraph
                            ]
                        } as ContentAtom
                    ]
                } as ContentMolecule
            ]
        } as ContentCompound,
        {
            bgColour: UniOfWarwickConfig.bgColour,
            heading: UniOfWarwickConfig.name,
            subheading: "January 2024 - March 2024",
            molecules: [
                {

                    heading: "Graduate Teaching Assistant",
                    subheading: "",
                    atoms: [
                        {
                            heading: "",
                            paragraphs: [
                                
                                {
                                    content: [
                                        "Helped first-year Computer Science students in their Java-based labs for the Design of Information Structures module.",
                                        " It was particularly very rewarding helping students understand recursion."
                                    ]
                                } as Paragraph
                            ],
                            context: "",
                            embedding: []
                        } as ContentAtom
                    ]
                } as ContentMolecule
            ]
        } as ContentCompound,
        {
            bgColour: VanguardConfig.bgColour,
            heading: VanguardConfig.name,
            subheading: "June 2023 - August 2023",
            molecules: [
                {
                    heading: "Software Engineer Intern",
                    subheading: "",
                    atoms: [
                        {
                            heading: "",
                            paragraphs: [
                                {
                                    content: [
                                        "Developed Python-based AWS Lambdas, triggered by AWS CloudWatch, to collect and store performance metrics, from multiple analytic sources in an AWS RDS for PostgreSQL instance.",
                                        " The data fascilitated downstream tasks and long term trend analysis using Microsoft Power BI."
                                    ]   
                                } as Paragraph
                            ],
                            context: "",
                            embedding: []
                        } as ContentAtom
                    ]
                } as ContentMolecule
            ]
        } as ContentCompound,
    ];
};