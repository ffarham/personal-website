import { MyStudentLoanConfig } from "../config/projects";
import { ContentMolecule, ContentAtom, HyperLink, ContentCompound, Paragraph } from "../types/content";

export const getProjectsContent = (): ContentCompound[] => {
    return [
        {
            bgColour: MyStudentLoanConfig.bgColour,
            heading: MyStudentLoanConfig.title,
            subheading: {
                text: "https://mystudentloan.uk",
                link: "https://mystudentloan.uk"
            } as HyperLink,
            molecules: [
                {
                    heading: "",
                    subheading: "",
                    atoms: [
                        {
                            heading: "Motivation",
                            paragraphs: [
                                {
                                    raw: "Faced with the question myself, I created a tool enabling UK graduates to make data driven decisions about their student loan repayments. This project also served as a great opportunity to learn Angular for my second rotation at Vanguard, and Go for backend development.",
                                    content: [
                                        "Faced with the question myself, I created a tool enabling UK graduates to make data driven decisions about their student loan repayments.",
                                        " This project also served as a great opportunity to learn Angular for my second rotation at Vanguard, and Go for backend development."
                                    ]
                                } as Paragraph
                            ],
                            context: "",
                            embedding: []
                        } as ContentAtom,
                        {
                            heading: "Technology",
                            paragraphs: [
                                {
                                    raw: "The frontend is developed using Angular and the backend using Go.",
                                    content: [
                                        "The frontend is developed using Angular and the backend using Go."
                                    ]
                                } as Paragraph,
                                {
                                    raw: "The backend was initially developed in Python using FastAPI to implement the business logic, and later ported to Go for performance. Developed a REST API load testing tool in Go and observed a 20x performance improvement over the Python version under high load.",
                                    content: [
                                        "The backend was initially developed in Python using FastAPI to implement the business logic, and later ported to Go for performance.",
                                        " Developed a REST API ",
                                        {
                                            text: "load testing tool",
                                            link: "https://github.com/ffarham/load-tester"
                                        } as HyperLink,
                                        " in Go and observed a 20x performance improvement over the Python version under high load."
                                    ]
                                } as Paragraph
                            ],
                            context: "",
                            embedding: []
                        } as ContentAtom
                    ]
                } as ContentMolecule,
            ]
        } as ContentCompound,
    ];
};