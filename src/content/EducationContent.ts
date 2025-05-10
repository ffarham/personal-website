import { ContentAtom, ContentCompound, ContentMolecule, HyperLink, Paragraph } from "../types/content";

export const getEducationContent = (): ContentCompound[] => {

    return [
        {
            heading: "University of Warwick",
            subheading: "September 2020 - June 2024",
            molecules: [
                {
                    heading: "MEng Computer Science",
                    subheading: "First Class (with Honours)",
                    atoms: [
                        {
                            heading: "Fourth Year Thesis - Graph Neural Networks for Computational Pathology",
                            paragraphs: [
                                {
                                    raw: "Reproduced the results from the SlideGraph⁺ paper which representes While Slide Images of breast cancer patients as graphs; enabling easier training and classification using Graph Neural Networks (GNNs). Insipired by the GraphCast model, I tested a hypothesis by developing a rectangular multi-mesh and introduced it as a hierarchical layer in the SlideGraph⁺ graph construction process. This allowed for multi-regional message passing and improved the state of the art (SOTA) by 0.03 AUC-ROC.",
                                    content: [
                                        "Reproduced the results from the ",
                                        {
                                            text: "SlideGraph⁺",
                                            link: "https://www.sciencedirect.com/science/article/pii/S1361841522001335"
                                        } as HyperLink,
                                        " paper which representes While Slide Images of breast cancer patients as graphs; enabling easier training and classification using Graph Neural Networks (GNNs).",
                                        " Insipired by the ",
                                        {
                                            text: "GraphCast",
                                            link: "https://www.science.org/stoken/author-tokens/ST-1550/full"
                                        } as HyperLink,
                                        " model, I tested a hypothesis by developing a rectangular multi-mesh and introduced it as a hierarchical layer in the SlideGraph⁺ graph construction process.",
                                        " This allowed for multi-regional message passing and improved the state of the art (SOTA) by 0.03 AUC-ROC."
                                    ]
                                } as Paragraph,
                                {
                                    raw: "Reproduced the results from the MesoGraph paper which represents Tissue MicroArray cores images of mesothelioma cancer patients as cell-level graphs. Tested a hypothesis by developed a novel learnable spatial-autocorrelation index to evaluate the effectiveness of the cellular ecosystem spatial organisation in classifying mesothelioma cancer. The model was 0.05 AUC-ROC shy of the SOTA achieved using GNNs.",
                                    content: [
                                        "Reproduced the results from the ",
                                        {
                                            text: "MesoGraph",
                                            link: "https://www.sciencedirect.com/science/article/pii/S2666379123004032"
                                        } as HyperLink,
                                        " paper which represents Tissue MicroArray cores images of mesothelioma cancer patients as cell-level graphs.",
                                        " Tested a hypothesis by developed a novel learnable spatial-autocorrelation index to evaluate the effectiveness of the cellular ecosystem spatial organisation in classifying mesothelioma cancer.",
                                        " The model was 0.05 AUC-ROC shy of the SOTA achieved using GNNs."
                                    ]
                                } as Paragraph
                            ],
                            context: "",
                            embedding:[]
                        } as ContentAtom,
                        {
                            heading: "Third Year Thesis - Influence Maximisation in the De Groot Model of Social Networks",
                            paragraphs: [
                                {
                                    raw: "Research problem aimed at finding k nodes that most affect the opinion of all agents in the network.Proved this problem to be NP-hard in the De Groot model and further proved the influence function to be monotone and submodular. This allowed for the use of the natural greedy hill-climbing algorithm, providing a (1-1/e)-approximation to the optimal solution. I also proposed an enhancement to the algorithm that instead maximises the sum of convergent beleifs during the candidate selection process, instead of the number of influenced agents. The algorithms were simulated on social networks generated using the Stochastic Block Model with varying re-wiring probabilities, using Python. For highly random social networks, the enhanced greedy algorithm showed approximately a 20% improvement in the number of influenced agents over the original.",
                                    content: [
                                        "Research problem aimed at finding k nodes that most affect the opinion of all agents in the network.",
                                        "Proved this problem to be NP-hard in the ",
                                        {
                                            text: "De Groot",
                                            link: "https://en.wikipedia.org/wiki/DeGroot_learning"
                                        } as HyperLink,
                                        " model and further proved the influence function to be monotone and submodular.",
                                        " This allowed for the use of the natural greedy hill-climbing algorithm, providing a (1-1/e)-approximation to the optimal solution.",
                                        " I also proposed an enhancement to the algorithm that instead maximises the sum of convergent beleifs during the candidate selection process, instead of the number of influenced agents.",
                                        " The algorithms were simulated on social networks generated using the Stochastic Block Model with varying re-wiring probabilities, using Python.",
                                        " For highly random social networks, the enhanced greedy algorithm showed approximately a 20% improvement in the number of influenced agents over the original."
                                    ]
                                } as Paragraph,

                            ]
                        } as ContentAtom
                    ]
                } as ContentMolecule
            ]
        } as ContentCompound,
        {
            heading: "Glenthorne High School",
            subheading: "September 2018 - July 2020",
            molecules: [
                {
                    heading: "A-levels",
                    atoms: [
                        {
                            heading: "",
                            paragraphs: [
                                {
                                    content: [
                                        "Mathematics A*",
                                        "\n",
                                        "Further Mathematics A*",
                                        "\n",
                                        "Computer Science A",
                                        "\n",
                                        "Physics A"
                                    ]
                                } as Paragraph,
                                {
                                    content: [
                                        "Volunteered to tutor Year 12 A-level Mathematics students at Glenthorne High School during my final year.",
                                        " I also received annual awards in Further Mathematics and Computer Science."
                                    ]
                                } as Paragraph
                            ],
                            context: "",
                            embedding: []
                        } as ContentAtom
                    ]
                } as ContentMolecule
            ]
        } as ContentCompound
    ];
};